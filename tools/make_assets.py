#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, deterministic)."""
import os
from PIL import Image, ImageDraw
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
def hx(c):return tuple(int(c[i:i+2],16) for i in (1,3,5))
BG,ACC,ACC2=hx("#201607"),hx("#fbbf24"),hx("#d97706")
def frame(p):
    im=Image.new("RGB",(1200,675),BG);d=ImageDraw.Draw(im,"RGBA")
    d.ellipse([820,-220,1420,380],fill=ACC+(70,))
    d.rounded_rectangle([60,50,300,92],20,fill=(255,255,255,30));d.text((82,62),"ARA 1152 - 127.0.0.1",fill=(255,255,255))
    d.text((60,120),"Senior Diary",fill=(255,255,255))
    for i,l in enumerate(["EN","PT","ES"]):
        x=950+i*70;d.rounded_rectangle([x,50,x+56,92],20,fill=ACC if i==0 else (255,255,255,30));d.text((x+16,62),l,fill=(20,20,20) if i==0 else (255,255,255))
    if "columns"=="ring":
        d.arc([90,220,390,520],-90,-90+int(360*p),fill=ACC,width=34);d.text((205,350),str(int(100*p)),fill=ACC)
    elif "columns"=="columns":
        for i in range(4):
            x=60+i*275;d.rounded_rectangle([x,230,x+255,560],18,fill=(255,255,255,24));d.rectangle([x,230,x+10,560],fill=ACC);d.text((x+34,270),str(int((i+2)*p*10)),fill=ACC)
    elif "columns"=="stack":
        for i in range(3):
            y=225+i*115;d.rounded_rectangle([80+i*28,y,760+i*28,y+92],22,fill=(255,255,255,26),outline=ACC,width=2);d.text((115+i*28,y+34),f"Task {i+1}",fill=(255,255,255))
    else:
        d.rounded_rectangle([60,230,640,420],22,fill=ACC2+(180,));d.rounded_rectangle([665,230,1140,420],22,fill=(255,255,255,24))
        d.rounded_rectangle([60,445,400,600],22,fill=(255,255,255,24));d.rounded_rectangle([425,445,1140,600],22,fill=(255,255,255,24))
        d.text((95,290),str(int(100*p)),fill=(255,255,255))
    d.rounded_rectangle([60,600,1140,640],14,fill=(255,255,255,20));d.rectangle([60,600,60+int(1080*p),640],fill=ACC)
    return im
if __name__=="__main__":
    frame(0.72).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(p/10) for p in range(2,11)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=180,loop=0)
    print("assets ok")
