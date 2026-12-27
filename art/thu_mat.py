"""Sheet of unlike faces, to judge the kit by eye."""
from chan_dung import *
T = [dict(sex='nam', dau='map', dang='beo', mat='ti', mui='to', may='beo', net='cuoi_lon', ao='tap_de', c='#f4f4f8', c2='#e05a4c', hat='bep', rau='ghi_dong', skin='thuong', cum=.86),
     dict(sex='nam', dau='hop', dang='gay_cao', mat='xech', mui='khoam', may='xech', net='gian', ao='the', c='#7a3a6a', toc='vuot', hair='muoi', rau='ca_tre', skin='nhot', vet=['ranh_mieng', 'nhan1']),
     dict(sex='nu', dau='tron', mat='to', net='nhay', ao='ca_ro', c='#ffb8cc', c2='#e0507a', toc='duoi', mai='lua', hair='nau', iris='hophach', vet=['tan_nhang']),
     dict(sex='nu', dau='xoan', mat='to_cup', net='hien', ao='ba_ba', c='#7fd084', toc='tet1', hat='non', vet=['ruoi_mat']),
     dict(sex='nu', dau='co', dang='cong', mat='gia', net='diu', ao='ba_ba', c='#8a5a3c', hat='moqua', hair='bac', vet=['nhan3'], mieng='trau', mui='to', may='bat'),
     dict(sex='nam', dau='vuong', dang='luc', mat='sau', mui='tet', may='ram', net='cau', ao='tap_de', c='#5a6a8c', c2='#7a4a34', toc='dinh', rau='quai', skin='ngam', vet=['seo_ma']),
     dict(sex='nu', dau='dai', dang='om', mat='xech', mui='nhon', may='cong', net='kenh', ao='ao_dai', c='#e8c060', c2='#a83c4c', toc='bui_cao', khuyen='to', cai='tram', mieng='son'),
     dict(sex='nam', dau='tran', dang='om', mat='tron', mui='cao', may='dai', net='mo', ao='the', c='#6a4a3c', toc='hoi', hair='bac', rau='de', kinh='nua', vet=['nhan2']),
     dict(sex='nam', age='tre', dau='be_bu', dang='be_bu', mat='hat', mui='hech', net='tuoi', ao='soc', c='#ffffff', c2='#4a4058', toc='dinh', mieng='sun', skin='thuong'),
     dict(sex='nu', age='tre', dau='be_gay', mat='be', net='nghich', ao='co_tron', c='#ffe07a', toc='tet2', hair='hung', vet=['tan_nhang', 'bang_mui']),
     dict(sex='nam', dau='le', dang='map', mat='cup', mui='do', may='bat', net='say', ao='ca_ro', c='#c8d0a8', c2='#7a8a5a', toc='lua', rau='lun', skin='thuong'),
     dict(sex='nam', dau='mom', dang='luc', mat='xech', mui='tet', may='noi', net='ac', ao='gi_le', c='#3a3a4a', toc='dinh', skin='rang', vet=['seo'], chot=0),
     dict(sex='nu', dau='map', dang='map', mat='cup', mui='cu', may='beo', net='tuoi', ao='tap_de', c='#8cbce8', c2='#ffffff', toc='bob', hair='bac', vet=['nhan1', 'ma_do'], cum=.86),
     dict(sex='nam', dau='nho', dang='om', mat='loi', mui='nho', may='cut', net='lo', ao='yem_jean', c='#4a8a5a', c2='#ffe9a8', toc='xu', kinh='to', hair='nau', tai='to'),
     dict(sex='nu', dau='dai', mat='mot_mi', mui='nhon', may='ngang', net='lanh', ao='yem', c='#6a6ab8', c2='#f0a0b8', toc='dai', mai='ngang', hair='cham', skin='nhot', vet=['ruoi_mieng']),
     dict(sex='nam', dau='mom', dang='cong', mat='gia', mui='khoam', may='dai', net='hien', ao='the', c='#e8c060', toc='hoi', hair='bac', rau='dai', vet=['nhan3'], tai='dai'),
     dict(sex='nam', dau='nhon', dang='cao', mat='phuong', mui='cao', may='xech', net='tu_tin', ao='so_mi', c='#6aa8e8', toc='re', iris='den'),
     dict(sex='nam', dau='vuong', dang='map', mat='ti', mui='cu', may='ram', net='khoe', ao='soc', c='#ffffff', c2='#3a6aa8', hat='luoitrai', hair='bac', rau='quai', skin='rang', chot=-1)]
if __name__ == '__main__':
    n = 6; r = (len(T)+n-1)//n; a = np.zeros((H*r, W*n, 3), np.uint8); a[:] = C('#cdeeb0')
    for i, p in enumerate(T): q = bust(p); y, x = (i//n)*H, (i % n)*W; z = q[..., 3] > 0; a[y:y+H, x:x+W][z] = q[z][:, :3]
    cv2.imwrite('/tmp/mat.png', cv2.resize(a, None, fx=1.6, fy=1.6, interpolation=cv2.INTER_NEAREST)[..., ::-1])
