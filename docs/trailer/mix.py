# mix.py EVENTS_DIR UI_EVENTS_DIR OUT.wav : the trailer's score, made here from waves and noise, and the game's own effects
import numpy as np, sys, os
from scipy.signal import lfilter, butter, fftconvolve, resample_poly
SR=48000; B=0.6; rng=np.random.default_rng(7)
ev,ui,out=sys.argv[1:4]
shots=[(l.split()[0],float(l.split()[1])/120) for l in open(ev+'/shots.txt')]
start={}; T=0
for n,d in shots: start[n]=T; T+=d
N=int((T+0.5)*SR); L=lambda: np.zeros((N,2))
def bw(x,f,kind,o=2): b,a=butter(o,np.array(f)/(SR/2),kind); return lfilter(b,a,x)
def add(bus,x,t,g=1,pan=0):
    i=int(t*SR)
    if x.ndim==1: x=np.stack([x*np.cos((pan+1)*np.pi/4),x*np.sin((pan+1)*np.pi/4)],1)*1.3
    if i<0: x=x[-i:]; i=0
    n=min(len(x),N-i)
    if n>0: bus[i:i+n]+=g*x[:n]
f0=lambda m:440*2**((m-69)/12)
def tt(d): return np.arange(int(d*SR))/SR
def saw(f,d,det=(0,),sweep=None):
    t=tt(d); y=np.zeros(len(t))
    for k in det:
        ph=(f*2**(k/1200)*t+rng.random())%1; s=2*ph-1; dt=f/SR
        # soften the edge
        s-=np.where(ph<dt,(2*ph/dt-(ph/dt)**2-1),np.where(ph>1-dt,((ph-1)/dt)**2+2*(ph-1)/dt+1,0)); y+=s
    return y/len(det)
def ad(n,a,d): t=np.arange(n)/SR; return np.minimum(1,t/a)*np.exp(-np.maximum(0,t-a)/d)
def shape(x,k): return np.tanh(k*x)/np.tanh(k)
# --- instruments
def boom(g=1,f=46,d=1.6):
    t=tt(d+1); ph=2*np.pi*np.cumsum(f*(1+2.6*np.exp(-t*26)))/SR
    y=np.sin(ph)*np.exp(-t/d*2.2); n=bw(rng.standard_normal(len(t)),900,'low')*np.exp(-t*28)*0.9
    return g*shape(y*1.3+n,1.6)
def taiko(g=1,f=82):
    t=tt(0.9); y=np.sin(2*np.pi*np.cumsum(f*(1+0.9*np.exp(-t*38)))/SR)*np.exp(-t*7.5); n=bw(rng.standard_normal(len(t)),[180,2400],'band')*np.exp(-t*40)
    return g*shape(y+0.8*n,1.4)
def hat(g=1,d=0.03): t=tt(0.16); return g*bw(rng.standard_normal(len(t)),7500,'high')*np.exp(-t/d)
def snare(g=1): t=tt(0.7); return g*(bw(rng.standard_normal(len(t)),[700,6500],'band')*np.exp(-t*13)+0.5*np.sin(2*np.pi*190*t)*np.exp(-t*24))
def braam(ms,d=2.3,g=1):
    t=tt(d); y=sum(saw(f0(m),d,(-9,0,8,-3)) for m in ms)/len(ms)
    e=np.minimum(1,t/0.03)*np.exp(-t/d*1.9); lo=bw(y,420,'low'); hi=bw(y,[420,2600],'band')*np.exp(-t*2.6)
    return g*shape((lo*1.5+hi)*e*2.2,1.8)
def pluck(m,g=1,bright=1800,d=0.17):
    y=saw(f0(m),0.45,(-5,5)); t=tt(0.45); e=ad(len(t),0.002,d); a=bw(y,bright,'low'); b=bw(y,bright*0.35,'low'); k=np.exp(-t*16)
    return g*(a*k+b*(1-k))*e
def bass(m,d=0.28,g=1): y=saw(f0(m),d,(-4,4)); y=bw(y,520,'low')+0.7*np.sin(2*np.pi*f0(m)*tt(d)); return g*shape(y*ad(len(y),0.004,d*0.7)*1.5,1.5)
def pad(ms,d,g=1,cut=1300,a=0.8,r=1.0):
    t=tt(d+r); chans=[]
    for s in (0,1):
        y=sum(saw(f0(m),d+r,(-8+s*3,7-s*2,1)) for m in ms)/len(ms); chans.append(bw(y,cut,'low'))
    e=np.minimum(1,t/a)*np.minimum(1,np.maximum(0,(d+r-t)/r)); return g*np.stack(chans,1)*e[:,None]
def riser(d,g=1,lo=300,hi=7000):
    t=tt(d); x=rng.standard_normal(len(t)); y=np.zeros(len(t)); k=16; w=len(t)//k
    for i in range(k):
        f=lo*(hi/lo)**(i/k); seg=bw(x,[f,min(f*2.2,20000)],'band',1); e=np.clip(1-np.abs(np.arange(len(t))-(i+0.5)*w)/w,0,1); y+=seg*e
    s=np.sin(2*np.pi*np.cumsum(110*2**(2.5*t/d))/SR)*0.25; return g*(y+s)*(t/d)**2.4
def rev(x,d=2.6,wet=0.3,lp=5200):
    n=int(d*1.6*SR); t=np.arange(n)/SR; o=np.zeros_like(x)
    for c in (0,1):
        ir=bw(rng.standard_normal(n),[160,lp],'band',1)*np.exp(-t*6.9/d)*np.minimum(1,t/0.012); ir/=np.sqrt((ir**2).sum()); o[:,c]=fftconvolve(x[:,c],ir)[:len(x)]
    return x+wet*o
# --- the score; b counts beats from the start
S={n:round(t/B) for n,t in start.items()}
dr,mu,lo,hit=L(),L(),L(),L(); at=lambda b:b*B
D=38 # D2
# planet and commander: air, a pulse far off
add(mu,pad([D,D+12,D+19],at(14),0.30,520,a=3,r=2),0)
add(mu,pad([D+24,D+29,D+31],at(9),0.12,1500,a=4,r=2),at(2))
for b in (0.5,4.5): add(lo,boom(0.55,38,2.4),at(b))
land=start['02-commander']+1.2
add(mu,riser(3.2,0.34),land-3.2); add(hit,boom(1.0,40,3),land+0.02); add(hit,braam([D-12,D,D+7],3.4,0.62),land)
# building: the machine wakes
b0,b1=S['03-base'],S['10-tanks']; seq=[0,12,7,12,3,12,7,10]; roots=[0,0,-4,-2]
for i in range((b1-b0)*4):
    b=b0+i/4; k=i/((b1-b0)*4); r=roots[int((b-b0)//8)%4] if b<b1-4 else -2
    m=D+12+r+seq[i%8]+(12 if i%16>=12 and k>.4 else 0)
    add(mu,pluck(m,0.20+0.12*k,900+2600*k),at(b),1,0.5*np.sin(i*1.1))
    if k>.25: add(dr,hat(0.05+0.09*k,0.02+0.02*(i%4==2)),at(b),1,0.3 if i%2 else -0.3)
for b in range(b0,b1):
    k=(b-b0)/(b1-b0); r=roots[((b-b0)//8)%4] if b<b1-4 else -2
    if b%2==0: add(lo,boom(0.42+0.3*k,42,0.8),at(b))
    if k>.33:
        for h in (0,.5,.75): add(lo,bass(D-12+r+(12 if h==.75 else 0),0.24,0.26+0.2*k),at(b+h))
    if k>.6 and b%2==1: add(dr,snare(0.16+0.1*k),at(b))
for j in range(b0,b1,8):
    r=roots[((j-b0)//8)%4]; add(mu,pad([D+12+r,D+15+r if r==0 else D+16+r,D+19+r],at(8),0.15,900,a=1.2),at(j))
add(mu,riser(at(4),0.42),at(b1-4))
for i in range(8): add(dr,taiko(0.3+0.06*i,100),at(b1-1+i/8))
# battle: everything
def battle(b0,b1,prog,g=1,half=False,lead=True):
    ost=[0,0,12,0,3,0,10,7]
    for b in range(b0,b1):
        r=prog[((b-b0)//4)%len(prog)]; q=(b-b0)%4
        for i in range(4):
            m=D+r+ost[((b-b0)*4+i)%8]; add(mu,pluck(m+12,0.25*g,2300,0.12),at(b+i/4),1,-0.45 if i%2 else 0.45); add(lo,bass(D-12+r+(0 if i!=3 else 12),0.13,0.44*g),at(b+i/4))
            add(dr,hat((0.15 if i%2==0 else 0.09)*g,0.022+(0.05 if i==2 else 0)),at(b+i/4),1,0.25)
        if not half or q in(0,): add(lo,boom(0.85*g,46,0.7),at(b))
        if q==(2 if half else 1) or (not half and q==3): add(dr,snare(0.42*g),at(b))
        for i in ((0,.75,1.5) if q==0 else (.5,.75) if q==3 else (.5,)): add(dr,taiko(0.36*g,78+8*(q%2)),at(b+i),1,0.35*(-1)**q)
        if q==0:
            maj=r in(-4,-2,3,-9); ch=[D+12+r,D+(16 if maj else 15)+r,D+19+r]
            add(mu,pad(ch+[ch[0]+12],at(4),0.24*g,1900,a=0.06,r=.35),at(b)); add(hit,braam([D-12+r,D+r],1.9,0.40*g),at(b))
            if lead:
                top=[ch[2]+12,ch[0]+24,ch[1]+12,ch[2]+12][((b-b0)//4)%4]; add(mu,pad([top],at(3.5),0.14*g,3200,a=0.08,r=.4),at(b))
battle(S['10-tanks'],S['20-dogfight'],[0,0,-4,-2,0,3,-4,-2,-2],lead=False)
battle(S['20-dogfight'],S['25-orbit'],[3,-2,-4,0,-4],0.95)
o0,o1=S['25-orbit'],S['30-silo']
add(mu,pad([D+12,D+19,D+26,D+31],at(o1-o0),0.30,2600,a=.3,r=1.5),at(o0)); add(hit,boom(0.9,38,2.5),at(o0))
for i in range((o1-o0)*4): add(mu,pluck(D+24+[0,7,12,14,19,14,12,7][i%8],0.19,3600,.2),at(o0+i/4),1,.6*np.sin(i))
for b in range(o0,o1): add(lo,boom(0.5,44,.6),at(b)); add(dr,hat(.13,.03),at(b+.5))
# the silo: it holds its breath
s0=S['30-silo']; add(mu,pad([D-12,D,D+1],at(4),0.34,420,a=.5,r=.6),at(s0))
for b in (0,.35,2,2.35): add(lo,boom(0.6 if b%1==0 else .38,40,.35),at(s0+b))
add(mu,riser(at(2.6),0.6,200,9000),at(s0+1.4))
for i in range(6): add(dr,taiko(0.25+.09*i,96),at(s0+3.25+i/8))
# titans and the thousand
t0,t1=S['40-colossus'],S['51-nuke']
battle(t0,t1,[0,-4,3,-2,0],1.1,half=True)
for b in range(t0,t1,2): add(hit,braam([D-24+12,D,D+7],1.5,0.5),at(b)) if (b-t0)%4==0 else add(dr,taiko(.8,64),at(b))
# the missile: rise, nothing, the end
n0=S['51-nuke']; ev51=[l.split() for l in open(ev+'/51-nuke.events')]
imp=start['51-nuke']+min(float(e[0]) for e in ev51 if e[1]=='blast' and float(e[2])>.12)
add(mu,pad([D,D+7,D+12,D+13],imp-at(n0),0.4,1500,a=.3,r=.08),at(n0)); add(mu,riser(imp-at(n0),0.85,250,11000),at(n0))
for i in range(int((imp-at(n0))/B*4)): add(dr,taiko(0.3+0.04*i,90),at(n0+i/4))
for bus in (dr,mu,lo,hit): # silence for the blast
    i=int((imp-.10)*SR); w=int(.09*SR); bus[i:i+w]*=np.linspace(1,0,w)[:,None]; bus[i+w:]=0
big=L(); add(big,boom(1.5,34,4.5),imp); add(big,boom(0.9,27,5),imp+.12)
t=tt(6); n=rng.standard_normal(len(t)); add(big,bw(n,240,'low')*np.exp(-t*.75)*np.minimum(1,t/.01)*3.2+bw(n,[300,2600],'band')*np.exp(-t*2.4)*.7,imp,.62)
add(big,np.sin(2*np.pi*3700*t)*np.exp(-t*.9)*np.minimum(1,t/.5)*.018,imp+.2)
# the title
e0=start['60-title']; en=L()
add(en,pad([D-12,D,D+7,D+12],5.2,.42,900,a=.8,r=1.6),e0-.1); add(en,pad([D+24,D+26,D+31],4.6,.2,2600,a=1.3,r=1.8),e0+.5); add(en,boom(1.1,38,3.2),e0+.72); add(en,braam([D-12,D,D+7,D+12],3.6,.6),e0+.72)
for i,m in enumerate([26,31,33,38]): add(en,pluck(D+m,.34,3600,.9),e0+1.7+i*B)
# --- the game's own effects
fx=L(); base={}
for f in os.listdir(ev+'/snd'):
    x=np.frombuffer(open(ev+'/snd/'+f,'rb').read(),'<i2')/32768; base[f[:-4]]=resample_poly(x,320,147)
level=dict(fire=.30,bolt=.30,gun=.34,shell=.55,cannon=.75,mortar=.6,missile=.55,bomb=.34,flame=.4,lance=.4,uber=1,stomp=2.4,thunder=1.1,blast=1.5,boom=1.0,gate=.7,placed=.5,finished=.42,ack=.22,click=.5,alert_info=0,alert_warn=0,alert_lost=0)
ph=np.array
for n,d in shots:
    src=(ui if n[:2] in('03','04','05','06') else ev)+'/'+n+'.events'; last={}; cnt=0
    for l in open(src):
        t,k,g,p=l.split(); t,g,p=float(t),float(g),float(p)
        if g<.03 or level.get(k,0)==0 or n[:2] in('01','60'): continue
        gap={'fire':.045,'bolt':.045,'gun':.05,'shell':.04}.get(k,.03)
        if t-last.get(k,-9)<gap: continue # only so many at once
        last[k]=t; x=base[k]; r=2**(rng.uniform(-2.2,2.2)/12) if k not in('click','ack','placed','finished') else 1
        if r!=1: x=np.interp(np.arange(0,len(x)-1,r),np.arange(len(x)),x)
        gg=level[k]*g**.6*(2.0 if n[:2] in('03','04','05','06') else 1)
        end=d-t+(.18 if k in('boom','blast','stomp','cannon','thunder') else .05) # a cut ends what was heard there
        m=int(min(len(x),max(end,.02)*SR)); x=x[:m].copy(); w=min(int(.04*SR),m); x[-w:]*=np.linspace(1,0,w)
        if k in('boom','blast','stomp','cannon','bomb','mortar','uber'): x=x+.9*bw(x,130,'low')
        add(fx,x,start[n]+t,gg,p*.75)
fx=rev(fx,1.1,.16)
def rms(x): return np.sqrt((x**2).mean())
score=rev(mu,2.8,.42)*.62+rev(dr,1.5,.28)*.72+lo*.72+rev(hit,2.4,.3)*.62
# effects push the score down a little while they are loud
e=np.abs(fx).max(1); e=lfilter([1-np.exp(-1/(.12*SR))],[1,-np.exp(-1/(.12*SR))],e); duck=1/(1+1.1*np.clip(e,0,.6))
i=int((imp-.1)*SR); score[:i]*=1
mix=score*duck[:,None]*.66+fx*1.12+rev(big,3.4,.35)*.72+rev(en,3.4,.45)*.62
hp=np.stack([bw(mix[:,c],27,'high') for c in(0,1)],1)
# glue and a ceiling
env=np.abs(hp).max(1); env=lfilter([1-np.exp(-1/(.2*SR))],[1,-np.exp(-1/(.2*SR))],env); gain=(1/np.maximum(1,(env/.30)))**.45
y=np.tanh(hp*gain[:,None]*1.02)*.92
fade=np.ones(N); k=int(.012*SR); fade[:k]=np.linspace(0,1,k); a=int((T-1.5)*SR); fade[a:]=np.clip(np.linspace(1,1-(N-a)/(1.5*SR),N-a),0,1)
y=y[:int(T*SR)]*fade[:int(T*SR),None]
import wave
w=wave.open(out,'wb'); w.setnchannels(2); w.setsampwidth(2); w.setframerate(SR); w.writeframes((np.clip(y,-1,1)*32767).astype('<i2').tobytes()); w.close()
print('length %.2f  impact %.2f  peak %.2f'%(T,imp,np.abs(y).max()))
for n,d in shots:
    a,b=int(start[n]*SR),int((start[n]+d)*SR); print('%-16s %6.2f  mix %6.1f dB  effects %6.1f  score %6.1f'%(n,start[n],20*np.log10(rms(y[a:b])+1e-9),20*np.log10(rms(fx[a:b]*1.12)+1e-9),20*np.log10(rms((score*duck[:,None]*.66)[a:b])+1e-9)))
