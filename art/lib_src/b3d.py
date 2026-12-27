"""Version B: modelling kit for a hand-moulded dough (tò he) world, rendered in Cycles."""
import bpy, bmesh, math, random, sys, os
import numpy as np
from mathutils import Vector, Matrix, Euler, noise
pi=math.pi
def reset():
    bpy.ops.wm.read_factory_settings(use_empty=True); M.clear()
M={}
def lin(h):
    h=h.lstrip('#'); f=lambda c:c/12.92 if c<=.04045 else ((c+.055)/1.055)**2.4
    return tuple(f(int(h[i:i+2],16)/255) for i in(0,2,4))+(1.,)
def mat(name,hexc,rough=.62,bump=.35,scale=9.,sss=.12,var=.06,emit=0,metal=0,coat=0.,trans=0.,hexb=None,mixs=2.2):
    """Dough: soft base colour, faint thumb marks, per-object tint shift."""
    if name in M: return M[name]
    m=bpy.data.materials.new(name); m.use_nodes=True; t=m.node_tree; N,Lk=t.nodes,t.links; b=N.get('Principled BSDF')
    if b is None: b=N.new('ShaderNodeBsdfPrincipled'); Lk.new(b.outputs[0],(N.get('Material Output') or N.new('ShaderNodeOutputMaterial')).inputs[0])
    b.inputs['Roughness'].default_value=rough; b.inputs['Metallic'].default_value=metal; b.inputs['Coat Weight'].default_value=coat
    if trans: b.inputs['Transmission Weight'].default_value=trans; b.inputs['IOR'].default_value=1.33
    if sss: b.inputs['Subsurface Weight'].default_value=sss; b.inputs['Subsurface Radius'].default_value=(.10,.05,.03); b.inputs['Subsurface Scale'].default_value=.35
    if emit: b.inputs['Emission Color'].default_value=lin(hexc); b.inputs['Emission Strength'].default_value=emit
    col=None
    if hexb:
        n=N.new('ShaderNodeTexNoise'); n.inputs['Scale'].default_value=mixs; n.inputs['Detail'].default_value=3; tc=N.new('ShaderNodeNewGeometry'); Lk.new(tc.outputs['Position'],n.inputs['Vector'])
        r=N.new('ShaderNodeValToRGB'); r.color_ramp.elements[0].position=.38; r.color_ramp.elements[1].position=.62; r.color_ramp.elements[0].color=lin(hexc); r.color_ramp.elements[1].color=lin(hexb); Lk.new(n.outputs[0],r.inputs[0]); col=r.outputs[0]
    if var:
        oi=N.new('ShaderNodeObjectInfo'); hs=N.new('ShaderNodeHueSaturation'); mr=N.new('ShaderNodeMapRange'); mr.inputs[3].default_value=1-var*2.2; mr.inputs[4].default_value=1+var*2.2; Lk.new(oi.outputs['Random'],mr.inputs[0]); Lk.new(mr.outputs[0],hs.inputs['Value'])
        mh=N.new('ShaderNodeMapRange'); mh.inputs[3].default_value=.5-var*.22; mh.inputs[4].default_value=.5+var*.22; Lk.new(oi.outputs['Random'],mh.inputs[0]); Lk.new(mh.outputs[0],hs.inputs['Hue'])
        if col: Lk.new(col,hs.inputs['Color'])
        else: hs.inputs['Color'].default_value=lin(hexc)
        col=hs.outputs[0]
    if col: Lk.new(col,b.inputs['Base Color'])
    else: b.inputs['Base Color'].default_value=lin(hexc)
    if bump:
        n=N.new('ShaderNodeTexNoise'); n.inputs['Scale'].default_value=scale; n.inputs['Detail'].default_value=4; n.inputs['Roughness'].default_value=.55; tc=N.new('ShaderNodeTexCoord'); Lk.new(tc.outputs['Object'],n.inputs['Vector'])
        bp=N.new('ShaderNodeBump'); bp.inputs['Strength'].default_value=bump; bp.inputs['Distance'].default_value=.03; Lk.new(n.outputs[0],bp.inputs['Height']); Lk.new(bp.outputs[0],b.inputs['Normal'])
    M[name]=m; return m
def mesh(verts,faces,name='m',smooth=True):
    m=bpy.data.meshes.new(name); m.from_pydata([tuple(v) for v in verts],[],faces); m.update()
    if smooth: m.polygons.foreach_set('use_smooth',[True]*len(m.polygons))
    return m
def lathe(prof,seg=28,name='lathe',wob=0,seed=0,caps=True):
    """Revolve (r,z) points around Z."""
    r=random.Random(seed); V=[];F=[]; n=len(prof)
    for i,(rad,z) in enumerate(prof):
        for s in range(seg): a=2*pi*s/seg; q=rad*(1+wob*noise.noise(Vector((math.cos(a)*1.5+seed,math.sin(a)*1.5,z*3)))) ; V.append((q*math.cos(a),q*math.sin(a),z))
    for i in range(n-1):
        for s in range(seg): a,b=i*seg+s,i*seg+(s+1)%seg; F.append((a,b,b+seg,a+seg))
    if caps: F.append(tuple(range(seg-1,-1,-1))); F.append(tuple((n-1)*seg+s for s in range(seg)))
    return mesh(V,F,name)
def rnd_prof(pts,k=5):
    """Smooth a profile with Catmull-Rom so lathes look moulded."""
    out=[]; n=len(pts); g=lambda i:pts[max(0,min(n-1,i))]
    for i in range(n-1):
        for j in range(k):
            t=j/k; a,b,c,d=g(i-1),g(i),g(i+1),g(i+2); out.append(tuple(.5*((2*b[q])+(-a[q]+c[q])*t+(2*a[q]-5*b[q]+4*c[q]-d[q])*t*t+(-a[q]+3*b[q]-3*c[q]+d[q])*t**3) for q in(0,1)))
    return [(max(r,0.0005),z) for r,z in out+[pts[-1]]]
def spl3(pts,k=6):
    out=[]; n=len(pts); g=lambda i:Vector(pts[max(0,min(n-1,i))])
    for i in range(n-1):
        for j in range(k): t=j/k; a,b,c,d=g(i-1),g(i),g(i+1),g(i+2); out.append(.5*((2*b)+(-a+c)*t+(2*a-5*b+4*c-d)*t*t+(-a+3*b-3*c+d)*t**3))
    return out+[Vector(pts[-1])]
def tube(pts,rad,seg=10,name='tube',flat=1.,k=6):
    """Rolled dough coil along a smooth curve; rad = number or list."""
    P=spl3(pts,k); n=len(P); R_=[rad]*n if not hasattr(rad,'__len__') else list(np.interp(np.linspace(0,1,n),np.linspace(0,1,len(rad)),rad)); V=[];F=[]; up=Vector((0,0,1)); prev=None
    for i,p in enumerate(P):
        t=(P[min(i+1,n-1)]-P[max(i-1,0)]); t=t.normalized() if t.length>1e-9 else Vector((0,0,1))
        if prev is None: x=t.cross(up); x=x if x.length>.05 else t.cross(Vector((1,0,0))); x.normalize()
        else: x=(prev-t*prev.dot(t)).normalized()
        prev=x; y=t.cross(x)
        for s in range(seg): a=2*pi*s/seg; V.append(p+x*math.cos(a)*R_[i]+y*math.sin(a)*R_[i]*flat)
    c0=len(V); V.append(P[0]-(P[1]-P[0]).normalized()*R_[0]*.6); V.append(P[-1]+(P[-1]-P[-2]).normalized()*R_[-1]*.6)
    for i in range(n-1):
        for s in range(seg): a,b=i*seg+s,i*seg+(s+1)%seg; F.append((a,b,b+seg,a+seg))
    for s in range(seg): F.append((c0,(s+1)%seg,s)); F.append((c0+1,(n-1)*seg+s,(n-1)*seg+(s+1)%seg))
    return mesh(V,F,name)
def ball(r=1.,sub=3,amp=0.,freq=1.6,seed=0,sc=(1,1,1),name='ball'):
    bm=bmesh.new(); bmesh.ops.create_icosphere(bm,subdivisions=sub,radius=1.)
    for v in bm.verts:
        q=1+(amp*noise.noise(v.co*freq+Vector((seed*3.1,seed*1.7,seed*.9))) if amp else 0); v.co=Vector((v.co.x*r*q*sc[0],v.co.y*r*q*sc[1],v.co.z*r*q*sc[2]))
    m=bpy.data.meshes.new(name); bm.to_mesh(m); bm.free(); m.polygons.foreach_set('use_smooth',[True]*len(m.polygons)); return m
def box(sx,sy,sz,bev=.04,seg=3,name='box',amp=0,seed=0,cuts=0):
    """Rounded slab, bottom at z=0."""
    bm=bmesh.new(); bmesh.ops.create_cube(bm,size=1.); 
    for v in bm.verts: v.co=Vector((v.co.x*sx,v.co.y*sy,(v.co.z+.5)*sz))
    if cuts: bmesh.ops.subdivide_edges(bm,edges=bm.edges[:],cuts=cuts,use_grid_fill=True)
    if bev and not cuts: bmesh.ops.bevel(bm,geom=bm.edges[:],offset=min(bev,sx*.45,sy*.45,sz*.45),segments=seg,profile=.5,affect='EDGES')
    if amp:
        for v in bm.verts: v.co+=Vector((noise.noise(v.co*1.7+Vector((seed,0,0))),noise.noise(v.co*1.7+Vector((0,seed,5))),noise.noise(v.co*1.7+Vector((9,0,seed)))))*amp
    m=bpy.data.meshes.new(name); bm.to_mesh(m); bm.free(); m.polygons.foreach_set('use_smooth',[True]*len(m.polygons)); 
    return m
def leaf(l=1.,w=.4,bend=.5,cup=.25,nx=6,ny=9,tip=1.6,wave=0,name='leaf',th=.02,base=.35):
    """Leaf grows along +Y from origin, bends toward -Z; slight thickness."""
    V=[];F=[]
    for side in(1,-1):
        for j in range(ny+1):
            t=j/ny; ww=w*(math.sin(pi*min(1,(t*(1-base*.0)+base*.25)/(1+base*.25))**(1/ (tip*.62+.0001)))**.9 if t<1 else 0.0)
            ww=w*max(0,math.sin(pi*t**.72))**.85*(1-.0*t) if t>0 else w*.10
            y=l*(math.sin(bend*t)/bend if bend else t); z=-l*((1-math.cos(bend*t))/bend if bend else 0)
            for i in range(nx+1):
                u=i/nx*2-1; V.append((u*ww,y+0*u,z+cup*w*u*u+wave*math.sin(t*14+u*2)*w*abs(u)+side*th*.5*(1-u*u)**.5*(1 if 0<t<1 else 0)))
    n=(nx+1); off=(ny+1)*n
    for j in range(ny):
        for i in range(nx): a=j*n+i; F.append((a,a+1,a+n+1,a+n)); b=a+off; F.append((b,b+n,b+n+1,b+1))
    return mesh(V,F,name)
def join(parts,name='grp'):
    """[(mesh, matrix, material)] -> one mesh with slots, so it can be instanced cheaply."""
    bm=bmesh.new(); mats=[]
    for me,mx,mt in parts:
        if isinstance(me,tuple): me=me[0]
        if mt is None:
            base=len(mats); src=list(me.materials); idx=[]
            for q in src:
                if q not in mats: mats.append(q)
                idx.append(mats.index(q))
        else:
            if mt not in mats: mats.append(mt)
            idx=[mats.index(mt)]
        n0=len(bm.faces); nv=len(bm.verts); bm.from_mesh(me); bm.verts.ensure_lookup_table(); bm.faces.ensure_lookup_table()
        vs=bm.verts[nv:]; bmesh.ops.transform(bm,matrix=mx or Matrix(),verts=vs)
        for f in bm.faces[n0:]: f.material_index=idx[f.material_index if mt is None else 0]; f.smooth=True
    m=bpy.data.meshes.new(name); bm.to_mesh(m); bm.free()
    for q in mats: m.materials.append(q)
    return m
def T(x=0,y=0,z=0,rx=0,ry=0,rz=0,s=1.,sx=None,sy=None,sz=None):
    S_=Matrix.Diagonal((sx or s,sy or s,sz or s,1)); return Matrix.Translation((x,y,z))@Euler((rx,ry,rz)).to_matrix().to_4x4()@S_
def put(me,mx=None,mt=None,name=None,parent=None):
    if mt is not None and (len(me.materials)==0): me.materials.append(mt)
    o=bpy.data.objects.new(name or me.name,me); bpy.context.scene.collection.objects.link(o); o.matrix_world=mx or Matrix(); return o
def align(d,up='Z'):
    """Rotation taking +Z to direction d."""
    return Vector((0,0,1)).rotation_difference(Vector(d).normalized()).to_matrix().to_4x4()
def camera(loc,target,lens=70,fstop=None,focus=None,shift=(0,0)):
    c=bpy.data.cameras.new('cam'); o=bpy.data.objects.new('cam',c); bpy.context.scene.collection.objects.link(o); o.location=loc; o.rotation_euler=(Vector(target)-Vector(loc)).to_track_quat('-Z','Y').to_euler(); c.lens=lens; c.sensor_width=36; c.shift_x,c.shift_y=shift; c.clip_end=500
    if fstop: c.dof.use_dof=True; c.dof.aperture_fstop=fstop; c.dof.focus_distance=focus or (Vector(target)-Vector(loc)).length
    bpy.context.scene.camera=o; return o
def sun(rot,strength=3.,col='#fff0d8',angle=4.):
    l=bpy.data.lights.new('sun','SUN'); l.energy=strength; l.color=lin(col)[:3]; l.angle=math.radians(angle); o=bpy.data.objects.new('sun',l); o.rotation_euler=[math.radians(a) for a in rot]; bpy.context.scene.collection.objects.link(o); return o
def area(loc,target,size,power,col='#ffffff'):
    l=bpy.data.lights.new('area','AREA'); l.energy=power; l.size=size; l.color=lin(col)[:3]; o=bpy.data.objects.new('area',l); o.location=loc; o.rotation_euler=(Vector(target)-Vector(loc)).to_track_quat('-Z','Y').to_euler(); bpy.context.scene.collection.objects.link(o); return o
def world(top='#bfe3f5',bottom='#f7ecd6',strength=1.):
    w=bpy.data.worlds.new('w'); bpy.context.scene.world=w; w.use_nodes=True; t=w.node_tree; N,L=t.nodes,t.links; bg=N.get('Background') or N.new('ShaderNodeBackground'); out=N.get('World Output') or N.new('ShaderNodeOutputWorld'); L.new(bg.outputs[0],out.inputs[0])
    tc=N.new('ShaderNodeTexCoord'); sp=N.new('ShaderNodeSeparateXYZ'); L.new(tc.outputs['Generated'],sp.inputs[0]); r=N.new('ShaderNodeValToRGB'); r.color_ramp.elements[0].position=.42; r.color_ramp.elements[0].color=lin(bottom); r.color_ramp.elements[1].position=.75; r.color_ramp.elements[1].color=lin(top); mr=N.new('ShaderNodeMapRange'); mr.inputs[1].default_value=-1; mr.inputs[2].default_value=1; L.new(sp.outputs[2],mr.inputs[0]); L.new(mr.outputs[0],r.inputs[0]); L.new(r.outputs[0],bg.inputs[0]); bg.inputs[1].default_value=strength
def render(path,w=1920,h=1080,spp=64,exposure=0.,look='AgX - Medium High Contrast',transform='AgX',transparent=False,pct=100):
    s=bpy.context.scene; s.render.engine='CYCLES'; c=s.cycles; c.device='CPU'; c.samples=spp; c.use_adaptive_sampling=True; c.adaptive_threshold=.02; c.use_denoising=True; c.denoiser='OPENIMAGEDENOISE'; c.max_bounces=5; c.diffuse_bounces=3; c.glossy_bounces=2; c.transmission_bounces=3; c.caustics_reflective=False; c.caustics_refractive=False; c.sample_clamp_indirect=4
    s.render.resolution_x,s.render.resolution_y=w,h; s.render.resolution_percentage=pct; s.render.film_transparent=transparent; s.render.image_settings.file_format='PNG'; s.render.image_settings.color_mode='RGBA' if transparent else 'RGB'; s.render.filepath=path; s.view_settings.view_transform=transform
    try: s.view_settings.look=look
    except Exception as e: print('look',e)
    s.view_settings.exposure=exposure; s.render.use_persistent_data=False; s.render.threads_mode='AUTO'; bpy.ops.render.render(write_still=True)
def project(o,pts,w=1920,h=1080):
    from bpy_extras.object_utils import world_to_camera_view as f
    bpy.context.view_layer.update(); return [(lambda q:(q.x*w,(1-q.y)*h))(f(bpy.context.scene,o,Vector(p))) for p in pts]
