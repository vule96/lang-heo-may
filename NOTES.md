# Làng Heo May: working notes (for me, keep current)
User = Vu, writes Vietnamese; call him "anh", me "tôi". Final look approved in chat: art of version E, width+layout of version A.
"Bản chốt" pictures: /home/claude/work/ship/chot (scripts /home/claude/work/f1..f4.py + lib/f_ui.py). 640x360 native, x3 on 1080p, tile 16, people 24x36 frames, portraits 168x184.
He asked: as MANY npcs as possible (promised > 60). Wide view of A. Features = PS1 + GBA + extras promised in chat:
 chợ phiên hằng tuần, góp vật liệu dựng lại cầu/đình/bến mở khu mới + người mới về làng, mương + guồng nước tưới tự động, sao chè/ủ rượu/muối dưa (để lâu quý hơn), ong + tằm + trâu cày, thang máy hầm mỏ, nút thu phóng (zoom out = width of A, zoom in = E).
 GBA extras: hầm 255 tầng, dụng cụ bị nguyền -> thần, ném đĩa với chó, cưới được nữ thần suối, thêm 3 căn nhà, bộ đá quý.
Rules from him: names/characters/maps/dialogue/art/music all original, nothing from Harvest Moon or other games; don't reuse UI of Chiếu Hết / Lật Bàn; one .exe, offline, nothing to install; Vietnamese with accents, natural speech; keyboard+mouse+gamepad; save on sleep, many slots, old saves must open in new versions; short tutorial in first days; seasonal music + sfx; 60 fps on i5-14600KF/RTX 5060 Ti;
 data in separate files; ponytail (least code that fully works, one small test for logic); send source; self-check pictures of every area/season/person; bot plays 3 years; ASK before running on his Windows PC; say plainly what was not tested; never drop a feature silently; each stage = playable .exe + short video with sound, then continue to next stage without waiting.
Design doc: Claude Doc 9e0c6cd0-1b98-4127-9a4c-29ede0fd8f51 (tab bf8fdab1-f755, body 7b6aeb23-15a6), 17 pending sections .34-.50 (session m9r4gw7yjde). One comment to leave at the end (first doc).
Canvas: a2e882c0-1522-4750-97fb-822142f758a3.
Tech: Go 1.27 + Ebitengine v2.9.4 (GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod, replace golang.org/x/* -> github.com/golang/*). CPU-drawn 640x360 frame, Ebitengine only shows it + input + audio.
Windows test here: env -i HOME=/tmp/h1 PATH=/usr/bin:/bin USER=root WINEDEBUG=-all WINEPREFIX=/tmp/wp5 LANG=C.UTF-8 EBITENGINE_GRAPHICS_LIBRARY=opengl LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a -s "-screen 0 1920x1080x24" /usr/lib/wine/wine64 X.exe  (works, 60 tps)
Art: python /home/claude/venv/bin/python in game/art (mat.py faces, toc.py hair+hats, chan_dung.py bust(), nguoi.py sprites, lib_src = old kit).
Faces: user complained (27 Dec 11:45) that all faces/expressions looked alike -> guong.py: DAU (head), DANG (build), MAT, MAY, MUI, mouths, NET (resting expression), marks; doi_mat.py assigned all 78. Cast sheet sent from /home/claude/work/ship. Moods for scenes: TAM (cuoi buon gian ngac ngai). Sprites 30x42 (nguoi.py) with builds. KEEP every new person unlike the others.
Design doc: all 17 sections filled; still to do: leave one comment, tick boxes per stage.
