"""Gera print.png e demo.gif (PIL) refletindo a UI marinho/rosa do ARA 156."""
from pathlib import Path
from PIL import Image,ImageDraw,ImageFont
RAIZ=Path(__file__).resolve().parents[1]; A=RAIZ/"assets"; A.mkdir(exist_ok=True)
def fonte(n,bold=False):
    p="/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    try: return ImageFont.truetype(p,n)
    except OSError: return ImageFont.load_default()
BG=(7,10,36);NEON=(244,114,182);TEXTO=(253,242,248);SUAVE=(249,168,212);VIDRO=(24,22,64)
def cartao(d,xy,r=24): d.rounded_rectangle(xy,r,fill=VIDRO,outline=(120,70,130),width=2)
def desenhar(fr="L'addition, s'il vous plaît.",pr="la-di-si-ôn, sil vu plé",
             pt="A conta, por favor.",virado=True,placar="7/8"):
    im=Image.new("RGB",(1200,750),BG);d=ImageDraw.Draw(im)
    for i in range(28): d.ellipse([860+i*8,-200+i*5,1400,-200+i*5+440],outline=(90,30,70))
    d.text((48,38),"Francês Essencial",font=fonte(52,True),fill=TEXTO)
    d.text((50,102),"ARA 156 · primeiras frases e pronúncia guiada · 127.0.0.1:1560",font=fonte(20),fill=SUAVE)
    for i,c in enumerate(["todas","cumprimentos","rua","restaurante","hotel"]):
        x=48+i*158;d.rounded_rectangle([x,140,x+146,178],19,fill=(219,39,119) if i==0 else VIDRO,outline=NEON)
        d.text((x+16,149),c,font=fonte(16),fill=TEXTO)
    cartao(d,[48,205,770,560])
    d.text((300,232),"RESTAURANTE · VOGAL NASAL",font=fonte(15,True),fill=NEON)
    d.text((90,278),fr,font=fonte(40,True),fill=TEXTO)
    d.text((90,348),f"/ {pr} /",font=fonte(32,True),fill=NEON)
    if virado:
        d.text((90,418),pt,font=fonte(26),fill=TEXTO)
        d.text((90,458),"'addition' termina em -ôn nasal.",font=fonte(17),fill=SUAVE)
    else:
        d.text((90,418),"toque para virar o cartão…",font=fonte(20),fill=SUAVE)
    d.rounded_rectangle([90,500,300,544],22,fill=(219,39,119))
    d.text((128,512),"Virar cartão",font=fonte(18,True),fill=(255,255,255))
    for i,(n,r) in enumerate([("24","frases"),("8","fenômenos"),(placar,"no quiz")]):
        x=802+i*120;cartao(d,[x,205,x+110,330],20)
        d.text((x+18,228),n,font=fonte(34,True),fill=NEON);d.text((x+12,282),r,font=fonte(13),fill=SUAVE)
    cartao(d,[802,355,1152,560]);d.text((830,378),"Quiz de significados",font=fonte(22,True),fill=TEXTO)
    d.text((830,422),"Bonjour !  /bon-júr/",font=fonte(19,True),fill=TEXTO)
    for i,o in enumerate(["Bom dia! / Olá!","Até logo!","Por favor."]):
        y=460+i*34;d.rounded_rectangle([830,y,1124,y+28],14,fill=(6,95,70) if i==0 and virado else (40,32,84),outline=NEON)
        d.text((844,y+5),o,font=fonte(15),fill=TEXTO)
    cartao(d,[48,585,1152,705]);d.text((80,606),"Os sons que importam",font=fonte(24,True),fill=TEXTO)
    for i,(n,c) in enumerate([("vogal nasal",8),("u francês",5),("letras mudas",3),("oi = uá",3)]):
        x=80+i*268;d.rounded_rectangle([x,650,x+250,688],16,fill=VIDRO,outline=NEON)
        d.text((x+16,659),f"{n} · {c}",font=fonte(16),fill=TEXTO)
    return im
desenhar().save(A/"print.png")
frames=[desenhar(virado=False,placar="–"),desenhar(placar="–"),
        desenhar("Bonjour !","bon-júr","Bom dia! / Olá!",True,"7/8"),desenhar(placar="8/8")]
frames[0].save(A/"demo.gif",save_all=True,append_images=frames[1:],duration=900,loop=0)
print("assets em",A)
