# Makes what noa.go draws: model.json (mesh and light), texture.png, eyes.png and mouths.png. Needs numpy and Pillow.
# Units: up is y, she looks at +z, and -x is the left of the picture. Run it from this folder: python build.py
import math,json,random
import numpy as np
from PIL import Image,ImageDraw,ImageFilter
random.seed(4); K=5
atlas=np.zeros((256,256,4),np.uint8)
SKIN=(226,172,143);SKD=(178,112,98);SKL=(240,196,164);HAIR=(44,28,38);HD=(22,13,22);HL=(104,62,66)
RED=(132,34,42);RD=(78,18,32);RL=(168,58,54);CREAM=(222,208,180);INK=(24,16,24);TEE=(214,206,194);TD=(150,138,146)
class T: # lienzo supermuestreado
    def __init__(s,w,h,bg=(0,0,0,0)): s.w,s.h=w,h; s.im=Image.new('RGBA',(w*K,h*K),bg if len(bg)==4 else bg+(255,))
    def lay(s,fn,blur=0,a=1):
        l=Image.new('RGBA',s.im.size,(0,0,0,0)); fn(ImageDraw.Draw(l))
        if blur:
            m=l.getchannel('A').filter(ImageFilter.GaussianBlur(blur*K)); c=l.convert('RGB'); col=next((x[1][:3] for x in (l.getcolors(1<<20) or []) if x[1][3]),(0,0,0)); l=Image.new('RGBA',l.size,col+(0,)); l.putalpha(m)
        if a<1: l.putalpha(l.getchannel('A').point(lambda v:int(v*a)))
        k=s.im.getchannel('A'); s.im=Image.alpha_composite(s.im,l)
        return s
    def poly(s,P,c,blur=0,a=1): return s.lay(lambda d:d.polygon([(x*K,y*K) for x,y in P],fill=c+(255,)),blur,a)
    def line(s,P,c,w=1,blur=0,a=1): return s.lay(lambda d:d.line([(x*K,y*K) for x,y in P],fill=c+(255,),width=max(1,int(w*K)),joint='curve'),blur,a)
    def oval(s,x,y,rx,ry,c,blur=0,a=1): return s.lay(lambda d:d.ellipse([(x-rx)*K,(y-ry)*K,(x+rx)*K,(y+ry)*K],fill=c+(255,)),blur,a)
    def grain(s,n):
        a=np.array(s.out()).astype(int); r=np.random.RandomState(3).randint(-n,n+1,a.shape[:2])[...,None]; a[...,:3]+=r; return np.clip(a,0,255).astype(np.uint8)
    def out(s):
        a=s.im.resize((s.w,s.h),Image.BOX); al=a.getchannel('A').point(lambda v:255 if v>120 else 0); b=np.array(a); b[...,3]=np.array(al); return b
R={}
def put(name,x,y,t,g=3):
    assert x+t.w<=256 and y+t.h<=256 and all(x>=a+c or a>=x+t.w or y>=b+d or b>=y+t.h for a,b,c,d in R.values()),name+' pisa otra textura'
    a=t.grain(g) if g else t.out(); atlas[y:y+t.h,x:x+t.w]=a; R[name]=(x,y,t.w,t.h)
# ---- cara: 80 px por unidad, barbilla en fila 90
FX=lambda x:64+x*80
FY=lambda y:90-y*80
P=lambda pts,s=1:[(FX(x*s),FY(y)) for x,y in pts]
# Each face: how open the eyes are (or a number under 0: -1 laughing, -2 closed), where they look, the inner and outer end
# of the brows and how much higher the one on the right is, the size of the iris, what is added, and the mouth at rest:
# half width, opening, lift of the corners, skew, teeth and tongue.
FACES={
'neutral':(.80,(0,0),(0,0,.028),1,'',(.115,0,.012,.018,0,0)),
'alegre':(-1,(0,0),(.03,.02,.01),1,'',(.135,.105,.05,0,1,1)),
'pensando':(.72,(3,-3),(0,.0,.05),1,'',(.075,0,-.004,.022,0,0)),
'sorprendido':(1.3,(0,0),(.045,.04,0),.85,'',(.055,.085,0,0,0,1)),
'atento':(.95,(0,0),(.015,.01,.012),1.05,'',(.12,0,.026,.004,0,0)),
'guino':(.85,(0,0),(.01,.0,.03),1,'wink',(.13,.045,.045,.022,1,0)),
'aburrido':(.36,(-3,0),(-.012,-.012,.0),1,'',(.095,0,-.012,-.004,0,0)),
'emocionado':(1.2,(0,0),(.045,.03,0),1.2,'shine',(.14,.11,.05,0,1,1)),
'confundido':(.85,(1,0),(.0,-.01,.07),.92,'',(.085,0,'wave',.012,0,0)),
'picara':(.55,(2.6,0),(-.012,.01,.06),1.05,'',(.135,.022,.034,.034,1,0)),
'triste':(.62,(0,2.2),(.05,-.03,0),1.05,'tear',(.09,0,-.034,0,0,0)),
'preocupada':(.9,(0,0),(.045,-.022,0),.95,'sweat',(.085,0,'wave',0,0,0)),
'asustada':(1.3,(0,0),(.06,-.01,0),.6,'sweat',(.115,.055,-.022,0,2,0)),
'avergonzada':(.55,(-2.6,2.4),(.035,-.02,0),1.05,'blush',(.07,0,'wave',0,0,0)),
'enamorada':(1.0,(0,0),(.035,.0,0),1.25,'blush shine',(.115,.02,.045,0,1,0)),
'orgullosa':(-2,(0,0),(.02,.02,.035),1,'',(.13,0,.034,.022,0,0)),
'dormida':(-2,(0,0),(.012,-.012,0),1,'',(.045,.03,0,0,0,0)),
'enojada':(.6,(0,0),(-.05,.03,0),.95,'angry',(.095,0,-.03,0,0,0)),
}
# The mouths while she speaks, by sound; "AA" is a loud A.
SOUNDS={'M':(.105,0),'F':(.105,.018),'S':(.12,.03),'E':(.125,.06),'I':(.14,.04),'A':(.115,.09),'AA':(.125,.13),'O':(.068,.09),'U':(.05,.05),'L':(.105,.048)}
MOODS=(-.022,.010,.036) # lift of the corners: sad, calm and glad
def face(name,shut,mouth):
    o,gaze,brow,iris,extra,_=FACES[name]
    t=T(128,96,SKIN)
    t.poly(P([(-.8,1.2),(.8,1.2),(.8,.74),(.3,.70),(0,.73),(-.3,.70),(-.8,.74)]),SKD,3,.9)       # shadow of the fringe
    for s in(-1,1):
        t.poly(P([(.40,1),(.8,1),(.8,-.2),(.2,-.2),(.34,.16),(.44,.4)],s),SKD,4,.85)
        t.oval(FX(.27*s),FY(.31),8,4,(214,112,100),3,.75); t.oval(FX(.21*s),FY(.5),12,8,(170,96,98),3,.6)
        if 'blush' in extra:
            t.oval(FX(.27*s),FY(.33),11,5,(224,84,84),2.5,.85); [t.line(P([(.22+k*.05,.345),(.205+k*.05,.30)],s),(188,56,64),.9) for k in range(3)]
    t.poly(P([(-.05,.42),(.0,.62),(.035,.42),(.03,.30),(-.03,.30)]),SKL,1.5,.9)
    t.poly(P([(-.05,.275),(.05,.275),(.02,.245),(-.02,.245)]),SKD,.7,1); t.line(P([(.045,.44),(.06,.33),(.045,.29)]),SKD,1.2,.8,.7)
    t.poly(P([(-.2,.0),(.2,.0),(.12,-.1),(-.12,-.1)]),SKD,1.5,.7)
    for s in(-1,1):
        bi=brow[0]; bo=brow[1]+(brow[2] if s==1 else 0); bm=(bi+bo)/2+(brow[2]*.5 if s==1 else 0)
        t.poly(P([(.075,.60+bi),(.12,.635+bi*.8+bm*.2),(.28,.665+bm),(.40,.61+bo),(.28,.635+bm),(.13,.602+bi*.8+bm*.2)],s),(38,22,30))
        e=o if shut==0 or o<0 else (o*.45 if shut==1 else -2)
        if 'wink' in extra and s==1: e=-1
        if e>0:
            top=.455+.085*e
            ey=[(.085,.43),(.12,top-.03),(.20,top),(.30,top-.005),(.375,.480),(.345,.405),(.25,.362),(.14,.375)]
            t.poly(P(ey,s),(226,214,208))
            m=Image.new('L',t.im.size,0); ImageDraw.Draw(m).polygon([(x*K,y*K) for x,y in P(ey,s)],fill=255); keep=t.im.copy()
            cx=FX(.215*s)+gaze[0]; cy=FY(.455)+gaze[1]; i=iris
            t.oval(cx,cy,6.2*i,7.6*i,(48,20,22)); t.oval(cx,cy+1,5.1*i,6.4*i,(148,70,28)); t.oval(cx,cy+3.6*i,3.6*i,2.8*i,(232,160,62)); t.oval(cx,cy+.2,2.2*i,3*i,(18,10,16)); t.oval(cx-2.4*i,cy-2.8*i,1.6,1.7,(255,250,240)); t.oval(cx+2.4*i,cy+2.6*i,.8,.8,(255,226,170))
            if 'shine' in extra: t.oval(cx-2.4*i,cy-2.6*i,2.5,2.6,(255,250,240)); t.oval(cx+2.7*i,cy+2.4*i,1.5,1.5,(255,240,220))
            t.poly(P([(.05,.60),(.42,.60),(.42,top-.045),(.05,top-.055)],s),(70,36,50),1,.6)
            keep.paste(t.im,(0,0),m); t.im=keep
            t.poly(P([(.07,.415),(.10,top-.035),(.19,top+.012),(.30,top+.012),(.385,.50),(.455,.535),(.40,.455),(.355,.43),(.35,.475),(.29,top-.028),(.20,top-.03),(.12,top-.055)],s),INK)
            t.line(P([(.14,.362),(.25,.347),(.34,.388)],s),(110,52,56),.9); t.line(P([(.11,top+.03),(.20,top+.05),(.32,top+.04)],s),(130,72,72),1)
            if 'tear' in extra and s==-1: t.poly(P([(.27,.36),(.30,.30),(.28,.27),(.25,.275),(.245,.305)],s),(176,206,222)); t.oval(FX(.268*s),FY(.292),.9,1.2,(240,250,255))
        elif e==-1: t.poly(P([(.075,.40),(.13,.47),(.215,.50),(.30,.475),(.40,.42),(.44,.44),(.39,.39),(.30,.44),(.215,.462),(.13,.435)],s),INK)
        else: t.poly(P([(.08,.445),(.14,.41),(.23,.39),(.32,.41),(.42,.47),(.44,.44),(.35,.385),(.23,.355),(.13,.38)],s),INK)
    if 'sweat' in extra: t.poly(P([(.40,.62),(.435,.55),(.42,.515),(.385,.515),(.37,.55)]),(176,206,222)); t.oval(FX(.392),FY(.545),.9,1.3,(240,250,255))
    if 'angry' in extra: [t.line(P([(x,.66),(x*.8,.58)]),(150,70,68),1) for x in(-.03,.03)]
    lips(t,*mouth)
    t.oval(FX(.17),FY(.215),.9,.9,(60,26,32))       # mole
    t.poly(P([(-.40,.31),(-.24,.27),(-.225,.325),(-.385,.365)]),(214,186,150)); t.poly(P([(-.34,.297),(-.285,.284),(-.27,.337),(-.325,.350)]),(190,150,118)) # plaster
    return t
def lips(t,w,h,lift,skew,teeth,tongue):
    LIP=(150,52,60); X=[-1+i/10 for i in range(21)]; c=.140+h*.18
    line=lambda x:c+(.012*math.sin(x*5) if lift=='wave' else lift*x*x)+skew*x
    top=[(x*w,line(x)+.002) for x in X]; bot=[(x*w,line(x)-h*max(0,1-abs(x)**2.6)**.6) for x in X]
    up=[(x*(w+.012),line(x)+.020*(1-x*x)**.5-.007*math.exp(-(x*5)**2)) for x in X]; low=[(x*(w+.012),y-(.030-.05*h)*(1-x*x)**.6) for x,(_,y) in zip(X,bot)]
    t.poly(P(up+low[::-1]),LIP)
    if h<.01:
        t.line(P([(x*(w+.022),line(x)-.004) for x in X]),(58,16,30),1.1); t.line(P([(-.03,c-.027),(.03,c-.027)]),(206,112,108),1); return
    m=Image.new('L',t.im.size,0); ImageDraw.Draw(m).polygon([(x*K,y*K) for x,y in P(top+bot[::-1])],fill=255); keep=t.im.copy()
    t.poly(P([(-1,1),(1,1),(1,-1),(-1,-1)]),(52,12,26))
    if tongue: t.oval(FX(0),FY(c-h*1.02),w*50,h*26,(176,70,74))
    if teeth: t.poly(P([(x,y+.02) for x,y in top]+[(x,y-min(.026,h*.45)) for x,y in top[::-1]]),(232,220,206))
    if teeth==2: t.poly(P([(x,y-.02) for x,y in bot]+[(x,y+.018) for x,y in bot[::-1]]),(222,208,196))
    keep.paste(t.im,(0,0),m); t.im=keep; t.line(P(top),(70,20,34),.8)
base=face('neutral',0,FACES['neutral'][5]); put('face',0,0,base,2)
EY=(8,26,112,44); MO=(36,70,56,26) # where they go on the face
gr=base.grain(2).astype(int)-base.out().astype(int)
def strip(rows,b,file): # one row for each, with its versions side by side
    crop=lambda t:np.clip(t.out().astype(int)+gr,0,255).astype(np.uint8)[b[1]:b[1]+b[3],b[0]:b[0]+b[2],:3]
    Image.fromarray(np.vstack([np.hstack([crop(t) for t in r]) for r in rows])).save(file,optimize=True)
strip([[face(f,shut,FACES[f][5]) for shut in range(3)] for f in FACES],EY,'eyes.png')
talk=lambda n,lift:SOUNDS[n]+(lift*(.4 if n in'OU' else 1),.006,0 if n in'OUM' else 1,n in('A','AA','L','O'))
strip([[face(f,0,FACES[f][5]) for f in FACES]]+[[face('neutral',0,talk(n,m)) for n in SOUNDS]+[base]*(len(FACES)-len(SOUNDS)) for m in MOODS],MO,'mouths.png')
# ---- pelo
def hair(w,h,tip,shine):
    t=T(w,h,HAIR)
    for i in range(int(w*1.6)):
        x=random.uniform(-2,w+2); c=random.choice([HD,HD,(62,38,48),(74,46,54)]); t.line([(x,0),(x+random.uniform(-2,2),h*.5),(x+random.uniform(-3,3),h)],c,random.uniform(.5,1.8),.2,.75)
    for y,a in shine:
        for i in range(int(w*.8)):
            x=random.uniform(0,w); l=random.uniform(3,9); t.line([(x,y-l),(x,y+l*.7)],HL,random.uniform(.6,1.6),.6,a)
    t.poly([(0,h*.7),(w,h*.7),(w,h),(0,h)],HD,h*.08,.6)
    if tip:
        e=Image.new('L',t.im.size,255); d=ImageDraw.Draw(e); x=0
        while x<w:
            s=random.uniform(3,7); d.polygon([(x*K,h*K),((x+s/2)*K,(h-random.uniform(tip*.3,tip))*K),((x+s)*K,h*K)],fill=0); x+=s*random.uniform(.7,1.3)
        t.im.putalpha(e)
    return t
put('hair',128,0,hair(64,128,9,[(30,.75),(38,.4)])); put('fringe',192,0,hair(64,40,4,[(15,.8)])); put('lock',192,40,hair(24,64,5,[(12,.5)]))
# ---- camiseta con gato
t=T(64,64,TEE); t.poly([(0,0),(14,0),(20,64),(0,64)],TD,4,.9); t.poly([(64,0),(50,0),(44,64),(64,64)],TD,4,.9)
t.oval(26,27,5,3,TD,2.5,.7); t.oval(38,27,5,3,TD,2.5,.7); t.poly([(20,56),(44,56),(46,64),(18,64)],TD,3,.8); t.line([(23,50),(30,54),(41,49)],TD,1,.5); t.line([(24,58),(33,60),(42,56)],TD,1,.5)
t.poly([(25,32),(27,36),(37,36),(39,32),(40,41),(36,46),(28,46),(24,41)],(40,26,36)); t.poly([(27.5,40),(31,41.5),(28.5,43)],(220,150,50)); t.poly([(36.5,40),(33,41.5),(35.5,43)],(220,150,50))
t.poly([(23,0),(41,0),(37,9),(32,12),(27,9)],SKIN); t.poly([(23,0),(41,0),(39,4),(25,4)],SKD,1.2,.8); t.line([(23,0),(27,9.5),(32,12.5),(37,9.5),(41,0)],(176,164,160),1.4)
put('tee',0,96,t)
# ---- cazadora
t=T(96,64,RED); 
for x in(16,34,60,80): t.poly([(x,0),(x+7,20),(x+3,64),(x-5,40)],RD,3,.8)
for x in(10,26,70,88): t.poly([(x,4),(x+4,30),(x,54),(x-3,30)],RL,2.5,.7)
t.poly([(0,50),(96,50),(96,56),(0,56)],RD,1.5,.9); 
for x in range(0,96,3): t.line([(x,56),(x,64)],RD,1.2)
t.line([(0,56),(96,56)],(60,14,26),1); t.line([(0,60),(96,60)],CREAM,1.6)
t.poly([(0,0),(4,0),(4,64),(0,64)],CREAM); t.poly([(92,0),(96,0),(96,64),(92,64)],CREAM); t.line([(4.5,0),(4.5,64)],(60,14,26),1); t.line([(91.5,0),(91.5,64)],(60,14,26),1)
put('jacket',160,192,t)
t=T(40,64,RED); t.poly([(0,0),(8,0),(8,64),(0,64)],RD,3,.9); t.poly([(32,0),(40,0),(40,64),(32,64)],RD,3,.9)
for y in(12,24,36,46): t.poly([(2,y),(20,y+5),(38,y-1),(20,y+9)],RD,1.5,.9); t.line([(8,y-3),(20,y+1),(32,y-4)],RL,2,1,.8)
t.poly([(8,0),(11,0),(11,55),(8,55)],CREAM); t.poly([(13,0),(16,0),(16,55),(13,55)],CREAM)
t.poly([(0,55),(40,55),(40,64),(0,64)],RD); [t.line([(x,56),(x,64)],(58,14,26),1.2) for x in range(0,40,3)]; t.line([(0,59.5),(40,59.5)],CREAM,1.6)
put('sleeve',160,128,t)
# ---- falda, medias, botas, piel, mano, telefono
t=T(96,40,(38,30,40)); 
for i in range(12): x=i*8; t.poly([(x,4),(x+3,4),(x+4,40),(x-1,40)],(14,10,18),.8); t.line([(x+5.5,5),(x+6.5,38)],(70,56,70),1.2,.6)
t.poly([(0,0),(96,0),(96,5),(0,5)],(18,12,20)); t.line([(0,35),(96,35)],(120,36,44),1.3); 
put('skirt',0,160,t)
t=T(32,32,SKIN); t.poly([(0,0),(7,0),(7,32),(0,32)],SKD,3); t.poly([(25,0),(32,0),(32,32),(25,32)],SKD,3); t.poly([(0,0),(32,0),(32,10),(0,10)],SKD,3); t.poly([(0,14),(32,14),(32,19),(0,19)],INK); t.oval(16,20,2.4,2.6,(214,160,70)); t.line([(14,21),(18,21)],(80,40,20),.8)
put('neck',0,200,t)
t=T(32,24,SKIN); t.poly([(0,16),(32,16),(32,24),(0,24)],SKD,3); [t.line([(x,9),(x,24)],SKD,1.1) for x in(4,8,12,16,20,24,28)]; t.poly([(0,20.5),(32,20.5),(32,24),(0,24)],(70,20,34)) ; t.poly([(0,0),(32,0),(32,4),(0,4)],SKD,1.5)
put('hand',32,200,t)
t=T(16,16,(190,40,48)); t.poly([(0,0),(5,0),(9,16),(0,16)],(110,20,34),1.5); t.line([(10,2),(12,13)],(232,96,88),1.5,.5); put('bow',112,232,t)

# ==== malla
V=[];UV=[];C=[];W=[];TR=[]
L=np.array([-.45,.62,.64]);L=L/np.linalg.norm(L)
def grid(rows,reg,w,uv=None,center=None,lo=.62,hi=1.12,ao=None):
    """rows[r][c]=(x,y,z). uv(r,c)->(0..1,0..1). w(x,y,z)->[cabeza,pelo,brazoD,brazoI]"""
    A=np.array(rows,float); n,m=A.shape[:2]; b=len(V); X,Y,WW,HH=R[reg]
    N=np.zeros_like(A)
    for r in range(n-1):
        for c in range(m-1):
            q=np.cross(A[r+1,c+1]-A[r,c],A[r,c+1]-A[r+1,c]); 
            for i,j in((0,0),(0,1),(1,0),(1,1)): N[r+i,c+j]+=q
    if np.allclose(A[:,0],A[:,-1]): s=N[:,0]+N[:,-1]; N[:,0]=N[:,-1]=s
    ce=np.array(center) if center is not None else None
    for r in range(n):
        for c in range(m):
            p=A[r,c]; k=N[r,c]/(np.linalg.norm(N[r,c])+1e-9); o=p-(ce if ce is not None else A[r].mean(0))
            if k@o<0:k=-k
            u,v=uv(r,c) if uv else (c/(m-1),r/(n-1))
            l=lo+(hi-lo)*max(0,.5+.5*(k@L))
            if ao: l*=ao(*p)
            V.append(p.tolist()); UV.append([X+.5+u*(WW-1),Y+.5+v*(HH-1)]); C.append(l); W.append(w(*p) if callable(w) else w)
    for r in range(n-1):
        for c in range(m-1):
            i=b+r*m+c; TR.append([i,i+1,i+m]); TR.append([i+1,i+m+1,i+m])
def ring(cx,y,cz,rx,rz,n,rot=0): return [(cx-math.sin(2*math.pi*i/n+rot)*rx,y,cz-math.cos(2*math.pi*i/n+rot)*rz) for i in range(n+1)]
def loft(rs,n,reg,w,vs=None,**k):
    f=lambda r,c:(c/n,vs[r]) 
    grid([ring(*r,n) for r in rs],reg,w,f if vs else None,**k)
def tube(path,rad,n,reg,w,vs=None,up=(0,0,1),**k): # tubo por un camino; u=.5 mira hacia 'up'
    Pn=np.array(path,float); rows=[]
    for i,p in enumerate(Pn):
        t=Pn[min(i+1,len(Pn)-1)]-Pn[max(i-1,0)]; t/=np.linalg.norm(t); f=np.array(up,float); f-=t*(f@t); f/=np.linalg.norm(f); s=np.cross(t,f); a,b=rad[i] if isinstance(rad[i],tuple) else (rad[i],)*2
        rows.append([tuple(p-s*a*math.sin(2*math.pi*c/n)*-1-f*b*math.cos(2*math.pi*c/n)) for c in range(n+1)])
    grid(rows,reg,w,(lambda r,c:(c/n,vs[r])) if vs else None,**k)
B=[0,0,0,0]; HE=[1,0,0,0]; AR=[0,0,1,0]; AL=[0,0,0,1]
Y0=4.86  # barbilla
# cabeza: columnas centro->lado, simetrica
H=[(1.10,[(0,.26),(.2,.22),(.34,.05),(.36,-.2)]),(.74,[(0,.485),(.23,.445),(.40,.24),(.45,-.1)]),(.60,[(0,.475),(.23,.44),(.415,.24),(.455,-.1)]),(.45,[(0,.485),(.22,.425),(.40,.235),(.45,-.1)]),(.29,[(0,.575),(.19,.43),(.365,.22),(.43,-.1)]),(.235,[(0,.50),(.175,.42),(.335,.20),(.41,-.1)]),(.13,[(0,.505),(.135,.405),(.25,.18),(.34,-.12)]),(.0,[(0,.465),(.06,.43),(.125,.20),(.22,-.12)]),(-.06,[(0,.20),(.05,.18),(.10,.05),(.15,-.14)])]
rows=[];uvs=[]
for y,cs in H:
    full=[(-x,z) for x,z in cs[:0:-1]]+cs; rows.append([(x,Y0+y,z) for x,z in full])
    uvs.append([((FX(x+math.copysign(.45*max(0,.42-z),x) if x else 0))/128,min(.985,max(.0,FY(y)/96))) for x,z in full])
grid(rows,'face',HE,lambda r,c:uvs[r][c],center=(0,Y0+.5,-.1),lo=.80,hi=1.06)
# casco de pelo: arriba anillos completos, luego solo laterales y espalda
def hw(x,y,z): return [0,1,0,0] if y>5.2 else [0,max(.25,1-(5.2-y)*.45),0,0]
n=12; top=[(0,6.16,-.10,.02,.02),(0,6.12,-.09,.26,.26),(0,5.97,-.08,.44,.46),(0,5.74,-.08,.535,.56)]
loft(top,n,'hair',hw,[0,.05,.13,.25],lo=.7,hi=1.2)
def back(y,rx,rz,cz,g): # de sien a sien por detras
    return [(-math.sin(a)*rx,y,cz-math.cos(a)*rz) for a in [(-1+2*i/8)*g for i in range(9)]]
bk=[back(5.74,.535,.56,-.08,2.05),back(5.45,.555,.58,-.09,1.95),back(5.1,.56,.58,-.10,1.85),back(4.7,.57,.52,-.16,1.75),back(4.2,.60,.44,-.26,1.6),back(3.65,.60,.36,-.34,1.5),back(3.2,.52,.28,-.36,1.45)]
grid(bk,'hair',hw,lambda r,c:(c/8,[.25,.36,.48,.62,.76,.90,1][r]),center=(0,4.6,.1),lo=.6,hi=1.15)
# flequillo recto y mechones laterales hime
fr=[[(math.sin(a)*r*1.0,y+dy*abs(math.sin(a)),-.08+math.cos(a)*r2) for a in [(-1+2*i/6)*1.12 for i in range(7)]] for y,r,r2,dy in((6.02,.38,.40,-.03),(5.80,.50,.60,-.02),(5.565,.52,.665,-.05))]
grid(fr,'fringe',HE,center=(0,5.6,-.1),lo=.8,hi=1.2)
for s in(-1,1):
    lk=[[(s*.44,5.72,.26),(s*.53,5.72,.10),(s*.55,5.72,-.12)],[(s*.44,5.35,.29),(s*.545,5.35,.12),(s*.56,5.35,-.12)],[(s*.40,4.98,.31),(s*.52,4.96,.15),(s*.55,4.95,-.08)],[(s*.37,4.66,.33),(s*.49,4.66,.18),(s*.53,4.66,-.02)]]
    grid(lk,'lock',HE,center=(0,5.2,0),lo=.75,hi=1.15)
    # mechon largo que cae por delante
    grid([[(s*.34,4.85,.20),(s*.50,4.85,.08)],[(s*.31,4.45,.42),(s*.52,4.45,.34)],[(s*.29,3.95,.53),(s*.50,3.95,.47)],[(s*.32,3.5,.54),(s*.46,3.5,.50)]],'hair',hw,lambda r,c:(.1+c*.22,.42+r*.193),center=(0,4,0),lo=.75,hi=1.15)
# lazo: dos picos y nudo
for s in(-1,1): grid([[(.34,5.98,.24),(.36,5.88,.28)],[(.34+s*.20-.02,6.16+(-.10 if s>0 else .08),.24),(.36+s*.22,5.92+(-.14 if s>0 else .02),.30)]],'bow',HE,center=(.3,5.9,0),lo=.8,hi=1.2)
# cuello y torso
loft([(0,4.98,-.06,.155,.16),(0,4.74,-.06,.155,.16),(0,4.58,-.04,.20,.18),(0,4.50,-.02,.36,.22)],8,'neck',lambda x,y,z:[1,0,0,0] if y>4.9 else B,[0,.45,.8,1],lo=.7,hi=1.05)
loft([(0,4.60,-.05,.18,.16),(0,4.50,-.02,.44,.24),(0,4.28,.0,.47,.30),(0,4.02,.035,.44,.375),(0,3.80,.0,.39,.30),(0,3.45,-.01,.315,.24),(0,3.28,-.01,.39,.28)],10,'tee',B,[0,.08,.25,.45,.6,.85,1],lo=.68,hi=1.08)
loft([(0,3.42,-.01,.37,.28),(0,3.25,-.01,.42,.32),(0,2.85,-.0,.60,.50),(0,2.42,.0,.75,.64)],12,'skirt',B,[0,.14,.55,1],lo=.6,hi=1.15)
# cazadora abierta: caida del hombro derecho de la pantalla
def jk(y,rx,rz,g,drop=0,cz=-.02):
    return [(-math.sin(a)*rx,y-drop*max(0,-math.sin(a)),cz-math.cos(a)*rz) for a in [(-1+2*i/10)*g for i in range(11)]]
J=[jk(4.60,.36,.30,2.2,.30),jk(4.48,.56,.36,2.35,.34),jk(4.18,.62,.44,2.45,.22),jk(3.80,.60,.47,2.45,.05),jk(3.45,.60,.45,2.4),jk(3.2,.62,.46,2.4),jk(3.05,.55,.42,2.4)]
grid([r[::-1] for r in J],'jacket',B,lo=.66,hi=1.12,center=(0,3.9,0))
# brazo derecho (izq. pantalla): estirado hacia la camara, que es el movil
tube([(-.40,4.45,-.03),(-.58,4.26,.12),(-.70,4.04,.52),(-.74,3.98,.92),(-.74,4.14,1.32),(-.71,4.34,1.64),(-.69,4.42,1.76)],[.15,.205,.215,.215,.21,.195,.135],7,'sleeve',AR,[0,.12,.32,.48,.66,.88,1],up=(.25,1,.3),lo=.66,hi=1.14)
for i,(p,w) in enumerate(zip(V,W)):
    k=1 if w[0] else (min(1,max(0,(p[1]-4.1)/.75)) if w[1] else 0); e=1-.11*k
    if k: p[0]*=e; p[2]=-.06+(p[2]+.06)*e; p[1]=(4.8+(p[1]-4.8)*e) if p[1]>4.8 else p[1]
rnd=lambda a,n:np.round(np.array(a,float),n).tolist()
D=dict(points=rnd(V,3),uv=rnd(UV,2),light=rnd(C,3),bones=rnd(W,2),triangles=TR,eyesAt=EY,mouthAt=MO,faces=list(FACES),sounds=list(SOUNDS),sleeve=R['sleeve'],hand=R['hand'],sun=rnd(L,4))
open('model.json','w',newline='\n').write(json.dumps(D,separators=(',',':'))+'\n')
Image.fromarray(atlas).save('texture.png',optimize=True); print(len(V),'points',len(TR),'triangles')
