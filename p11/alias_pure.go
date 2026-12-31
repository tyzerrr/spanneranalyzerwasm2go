//go:build !arm64 && !amd64

package p11

import (
	base "github.com/tyzerrr/spanneranalyzerwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn68 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn68
func Fn68(*base.Module, int32, int32)

//go:linkname Fn75 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn75
func Fn75(*base.Module, int32, int32) int32

//go:linkname Fn82 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn82
func Fn82(*base.Module, int32, int64)

//go:linkname Fn93 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn93
func Fn93(*base.Module, int32, int32, int32) int32

//go:linkname Fn98 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn98
func Fn98(*base.Module, int32, int32)

//go:linkname Fn101 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn101
func Fn101(*base.Module, int32, int32)

//go:linkname Fn102 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn102
func Fn102(*base.Module, int32, int32)

//go:linkname Fn103 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn103
func Fn103(*base.Module, int32)

//go:linkname Fn111 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn111
func Fn111(*base.Module, int32) int32

//go:linkname Fn120 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn120
func Fn120(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn121 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn121
func Fn121(*base.Module, int32, int32)

//go:linkname Fn122 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn122
func Fn122(*base.Module, int32, int32) int32

//go:linkname Fn123 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn123
func Fn123(*base.Module, int32, int32) int32

//go:linkname Fn128 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn128
func Fn128(*base.Module, int32, int32, int32, int32)

//go:linkname Fn131 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn131
func Fn131(*base.Module, int32, int32)

//go:linkname Fn133 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn133
func Fn133(*base.Module, int32)

//go:linkname Fn136 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn136
func Fn136(*base.Module, int32) int32

//go:linkname Fn140 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn140
func Fn140(*base.Module, int32, int32) int32

//go:linkname Fn147 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn147
func Fn147(*base.Module, int32, int32, int32)

//go:linkname Fn148 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn148
func Fn148(*base.Module, int32) int32

//go:linkname Fn149 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn149
func Fn149(*base.Module, int32, int32) int32

//go:linkname Fn153 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn153
func Fn153(*base.Module, int32, int32, int32) int32

//go:linkname Fn154 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn154
func Fn154(*base.Module, int32, int32)

//go:linkname Fn155 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn155
func Fn155(*base.Module, int32) int32

//go:linkname Fn161 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn161
func Fn161(*base.Module, int64, int64, int32) int32

//go:linkname Fn162 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn162
func Fn162(*base.Module, int32)

//go:linkname Fn176 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn176
func Fn176(*base.Module, int32, int32, int32) int32

//go:linkname Fn187 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn187
func Fn187(*base.Module, int32, int32, int32) int32

//go:linkname Fn189 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn189
func Fn189(*base.Module, int32)

//go:linkname Fn190 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn190
func Fn190(*base.Module, int32, int32) int32

//go:linkname Fn191 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn191
func Fn191(*base.Module, int32, int32)

//go:linkname Fn193 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn193
func Fn193(*base.Module, int32, int32) int32

//go:linkname Fn195 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn195
func Fn195(*base.Module, int32, int32)

//go:linkname Fn197 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn197
func Fn197(*base.Module, int32, int32) int32

//go:linkname Fn198 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn198
func Fn198(*base.Module, int32, int32, int32) int32

//go:linkname Fn201 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn201
func Fn201(*base.Module, int32)

//go:linkname Fn203 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn203
func Fn203(*base.Module, int32, int32) int32

//go:linkname Fn207 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn207
func Fn207(*base.Module, int32, int32)

//go:linkname Fn216 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn216
func Fn216(*base.Module, int32, int32, int32) int32

//go:linkname Fn217 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn217
func Fn217(*base.Module, int32)

//go:linkname Fn222 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn222
func Fn222(*base.Module, int32) int32

//go:linkname Fn223 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn223
func Fn223(*base.Module, int32)

//go:linkname Fn224 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn224
func Fn224(*base.Module, int32, int32) int32

//go:linkname Fn227 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn227
func Fn227(*base.Module, int32, int32) int32

//go:linkname Fn230 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn230
func Fn230(*base.Module, int32)

//go:linkname Fn231 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn231
func Fn231(*base.Module, int32) int32

//go:linkname Fn233 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn233
func Fn233(*base.Module, int32)

//go:linkname Fn235 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn235
func Fn235(*base.Module, int32)

//go:linkname Fn246 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn246
func Fn246(*base.Module, int32, int32)

//go:linkname Fn251 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn251
func Fn251(*base.Module, int32, int32)

//go:linkname Fn255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn255
func Fn255(*base.Module, int32, int32, int32)

//go:linkname Fn256 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn256
func Fn256(*base.Module, int32, int32) int32

//go:linkname Fn263 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn263
func Fn263(*base.Module, int32, int32)

//go:linkname Fn267 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn267
func Fn267(*base.Module, int32, int32) int32

//go:linkname Fn269 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn269
func Fn269(*base.Module, int32, int32)

//go:linkname Fn270 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn270
func Fn270(*base.Module, int32, int32) int32

//go:linkname Fn284 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn284
func Fn284(*base.Module, int32) int32

//go:linkname Fn293 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn293
func Fn293(*base.Module, int32, int32) int32

//go:linkname Fn296 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn296
func Fn296(*base.Module, int64, int32, int32) int64

//go:linkname Fn301 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn301
func Fn301(*base.Module, int32, int32) int32

//go:linkname Fn305 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn305
func Fn305(*base.Module, int32, int32)

//go:linkname Fn309 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn309
func Fn309(*base.Module, int32, int32, int32) int32

//go:linkname Fn310 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn310
func Fn310(*base.Module, int32, int32, int32)

//go:linkname Fn322 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn322
func Fn322(*base.Module, int32, int32, int32) int32

//go:linkname Fn331 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn331
func Fn331(*base.Module, int32)

//go:linkname Fn334 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn334
func Fn334(*base.Module, int32)

//go:linkname Fn338 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn338
func Fn338(*base.Module, int32)

//go:linkname Fn341 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn341
func Fn341(*base.Module, int32, int32, int32) int32

//go:linkname Fn346 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn346
func Fn346(*base.Module, int32, int32)

//go:linkname Fn347 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn347
func Fn347(*base.Module, int32, int32, int32)

//go:linkname Fn349 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn349
func Fn349(*base.Module, int32)

//go:linkname Fn350 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn350
func Fn350(*base.Module, int32, int32, int32)

//go:linkname Fn351 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn351
func Fn351(*base.Module, int32, int32, int32, int32)

//go:linkname Fn353 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn353
func Fn353(*base.Module, int32, int32, int32, int32)

//go:linkname Fn357 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn357
func Fn357(*base.Module, int32, int32)

//go:linkname Fn358 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn358
func Fn358(*base.Module, int32, int32, int32, int32)

//go:linkname Fn359 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn359
func Fn359(*base.Module, int32, int32, int32)

//go:linkname Fn360 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn360
func Fn360(*base.Module, int32, int32, int32)

//go:linkname Fn361 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn361
func Fn361(*base.Module, int32, int32)

//go:linkname Fn363 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn363
func Fn363(*base.Module, int32) int32

//go:linkname Fn364 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn364
func Fn364(*base.Module, int32, int32)

//go:linkname Fn370 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn370
func Fn370(*base.Module, int32, int32) int32

//go:linkname Fn371 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn371
func Fn371(*base.Module, int32, int32, int32, int32)

//go:linkname Fn376 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn376
func Fn376(*base.Module, int32, int32, int32)

//go:linkname Fn377 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn377
func Fn377(*base.Module, int32, int32, int32)

//go:linkname Fn382 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn382
func Fn382(*base.Module, int32, int32)

//go:linkname Fn384 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn384
func Fn384(*base.Module, int32, int32) int32

//go:linkname Fn392 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn392
func Fn392(*base.Module, int32, int32) int32

//go:linkname Fn400 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn400
func Fn400(*base.Module, int32, int32, int32)

//go:linkname Fn401 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn401
func Fn401(*base.Module, int32, int32)

//go:linkname Fn402 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn402
func Fn402(*base.Module, int32, int32, int32, int32)

//go:linkname Fn428 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn428
func Fn428(*base.Module, int32, int32, int32)

//go:linkname Fn429 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn429
func Fn429(*base.Module, int32, int32, int32)

//go:linkname Fn430 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn430
func Fn430(*base.Module, int32, int32) int32

//go:linkname Fn436 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn436
func Fn436(*base.Module, int32, int32)

//go:linkname Fn440 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn440
func Fn440(*base.Module, int32) int32

//go:linkname Fn441 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn441
func Fn441(*base.Module, int32, int32)

//go:linkname Fn443 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn443
func Fn443(*base.Module, int32, int32)

//go:linkname Fn453 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn453
func Fn453(*base.Module, int32) int32

//go:linkname Fn455 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn455
func Fn455(*base.Module, int32, int32) int32

//go:linkname Fn467 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn467
func Fn467(*base.Module, int32, int32)

//go:linkname Fn475 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn475
func Fn475(*base.Module, int32, int32) int32

//go:linkname Fn479 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn479
func Fn479(*base.Module, int32, int32) int32

//go:linkname Fn500 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn500
func Fn500(*base.Module, int32, int32, int32) int32

//go:linkname Fn503 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn503
func Fn503(*base.Module, int32, int32, int32)

//go:linkname Fn514 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn514
func Fn514(*base.Module, int32, int32) int32

//go:linkname Fn517 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn517
func Fn517(*base.Module, int32, int32)

//go:linkname Fn518 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn518
func Fn518(*base.Module, int32) int32

//go:linkname Fn520 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn520
func Fn520(*base.Module, int32, int32, int32)

//go:linkname Fn521 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn521
func Fn521(*base.Module, int32, int32)

//go:linkname Fn528 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn528
func Fn528(*base.Module, int32, int32) int32

//go:linkname Fn536 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn536
func Fn536(*base.Module, int32, int32, int32)

//go:linkname Fn537 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn537
func Fn537(*base.Module, int32, int32, int32)

//go:linkname Fn544 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn544
func Fn544(*base.Module, int32, int32, int32)

//go:linkname Fn549 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn549
func Fn549(*base.Module, int32)

//go:linkname Fn550 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn550
func Fn550(*base.Module, int32)

//go:linkname Fn551 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn551
func Fn551(*base.Module, int32, int32)

//go:linkname Fn573 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn573
func Fn573(*base.Module, int32, int32) int32

//go:linkname Fn587 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn587
func Fn587(*base.Module, int32) int32

//go:linkname Fn590 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn590
func Fn590(*base.Module, int32)

//go:linkname Fn591 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn591
func Fn591(*base.Module, int32, int32, int32)

//go:linkname Fn601 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn601
func Fn601(*base.Module, int32, int32, int32)

//go:linkname Fn602 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn602
func Fn602(*base.Module, int32, int32, int32)

//go:linkname Fn606 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn606
func Fn606(*base.Module, int32) int32

//go:linkname Fn607 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn607
func Fn607(*base.Module, int32) int32

//go:linkname Fn611 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn611
func Fn611(*base.Module, int32) int32

//go:linkname Fn612 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn612
func Fn612(*base.Module, int32)

//go:linkname Fn615 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn615
func Fn615(*base.Module, int32) int32

//go:linkname Fn618 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn618
func Fn618(*base.Module, int32)

//go:linkname Fn624 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn624
func Fn624(*base.Module, int32, int32)

//go:linkname Fn625 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn625
func Fn625(*base.Module, int32, int32) int32

//go:linkname Fn626 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn626
func Fn626(*base.Module, int32)

//go:linkname Fn637 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn637
func Fn637(*base.Module, int32, int32)

//go:linkname Fn638 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn638
func Fn638(*base.Module, int32, int32)

//go:linkname Fn641 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn641
func Fn641(*base.Module, int32, int32)

//go:linkname Fn649 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn649
func Fn649(*base.Module, int32) int32

//go:linkname Fn668 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn668
func Fn668(*base.Module, int32) int32

//go:linkname Fn670 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn670
func Fn670(*base.Module, int32, int32) int32

//go:linkname Fn672 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn672
func Fn672(*base.Module, int32)

//go:linkname Fn680 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn680
func Fn680(*base.Module, int32)

//go:linkname Fn682 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn682
func Fn682(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn685 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn685
func Fn685(*base.Module, int32)

//go:linkname Fn686 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn686
func Fn686(*base.Module, int32) int32

//go:linkname Fn688 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn688
func Fn688(*base.Module, int32, int32) int32

//go:linkname Fn703 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn703
func Fn703(*base.Module, int32, int32, int32) int32

//go:linkname Fn711 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn711
func Fn711(*base.Module, int32)

//go:linkname Fn723 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn723
func Fn723(*base.Module, int64, int32) int32

//go:linkname Fn727 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn727
func Fn727(*base.Module, int32) int32

//go:linkname Fn731 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn731
func Fn731(*base.Module, int32)

//go:linkname Fn732 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn732
func Fn732(*base.Module, int32)

//go:linkname Fn757 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn757
func Fn757(*base.Module, int32) int32

//go:linkname Fn784 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn784
func Fn784(*base.Module, int32, int32, int32)

//go:linkname Fn792 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn792
func Fn792(*base.Module, int32, int32)

//go:linkname Fn793 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn793
func Fn793(*base.Module, int32)

//go:linkname Fn805 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn805
func Fn805(*base.Module, int32, int32, int32)

//go:linkname Fn808 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn808
func Fn808(*base.Module, int32, int32, int32, int32)

//go:linkname Fn811 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn811
func Fn811(*base.Module, int32, int32, int32, int32)

//go:linkname Fn814 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn814
func Fn814(*base.Module, int32, int32) int32

//go:linkname Fn817 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn817
func Fn817(*base.Module, int32, int32, int32)

//go:linkname Fn820 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn820
func Fn820(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn822 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn822
func Fn822(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn829 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn829
func Fn829(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn836 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn836
func Fn836(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn932 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn932
func Fn932(*base.Module, int32, int32, int32, int32)

//go:linkname Fn971 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn971
func Fn971(*base.Module, int32, int32) int32

//go:linkname Fn977 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn977
func Fn977(*base.Module, int32, int32)

//go:linkname Fn978 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn978
func Fn978(*base.Module, int32, int32)

//go:linkname Fn986 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn986
func Fn986(*base.Module, int32, int32, int32) int32

//go:linkname Fn992 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn992
func Fn992(*base.Module, int32, int32)

//go:linkname Fn1002 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1002
func Fn1002(*base.Module, int32, int32)

//go:linkname Fn1023 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1023
func Fn1023(*base.Module, int32, int32)

//go:linkname Fn1026 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1026
func Fn1026(*base.Module, int32)

//go:linkname Fn1044 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1044
func Fn1044(*base.Module, int32, int32)

//go:linkname Fn1048 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1048
func Fn1048(*base.Module, int32, int32)

//go:linkname Fn1057 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1057
func Fn1057(*base.Module, int32) int32

//go:linkname Fn1064 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1064
func Fn1064(*base.Module, int32) int32

//go:linkname Fn1073 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1073
func Fn1073(*base.Module, int32, int32)

//go:linkname Fn1074 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1074
func Fn1074(*base.Module, int32)

//go:linkname Fn1096 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1096
func Fn1096(*base.Module, int32, int32) int32

//go:linkname Fn1097 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1097
func Fn1097(*base.Module, int32) int32

//go:linkname Fn1103 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1103
func Fn1103(*base.Module, int32)

//go:linkname Fn1111 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1111
func Fn1111(*base.Module, int32, int32, int32)

//go:linkname Fn1131 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1131
func Fn1131(*base.Module, int32, int32, int32)

//go:linkname Fn1153 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1153
func Fn1153(*base.Module, int32)

//go:linkname Fn1154 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1154
func Fn1154(*base.Module, int32)

//go:linkname Fn1158 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1158
func Fn1158(*base.Module, int32) int32

//go:linkname Fn1159 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1159
func Fn1159(*base.Module, int32)

//go:linkname Fn1160 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1160
func Fn1160(*base.Module, int32)

//go:linkname Fn1177 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1177
func Fn1177(*base.Module, int32, int32) int32

//go:linkname Fn1188 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1188
func Fn1188(*base.Module, int32)

//go:linkname Fn1210 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1210
func Fn1210(*base.Module, int32) int32

//go:linkname Fn1226 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1226
func Fn1226(*base.Module, int32, int32)

//go:linkname Fn1234 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1234
func Fn1234(*base.Module, int32, int32)

//go:linkname Fn1235 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1235
func Fn1235(*base.Module, int32, int32) int32

//go:linkname Fn1236 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1236
func Fn1236(*base.Module, int32, int32) int32

//go:linkname Fn1237 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1237
func Fn1237(*base.Module, int32, int32) int32

//go:linkname Fn1254 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1254
func Fn1254(*base.Module, int32, int32, int32) int32

//go:linkname Fn1258 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1258
func Fn1258(*base.Module, int32, int32) int32

//go:linkname Fn1286 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1286
func Fn1286(*base.Module, int32, int32, int32)

//go:linkname Fn1348 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1348
func Fn1348(*base.Module, int32, int32) int32

//go:linkname Fn1381 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1381
func Fn1381(*base.Module, int32)

//go:linkname Fn1610 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1610
func Fn1610(*base.Module, int32)

//go:linkname Fn1613 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1613
func Fn1613(*base.Module, int32)

//go:linkname Fn1627 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1627
func Fn1627(*base.Module, int32, int32, int32)

//go:linkname Fn1630 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1630
func Fn1630(*base.Module, int32, int32, int32)

//go:linkname Fn1657 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1657
func Fn1657(*base.Module, int32, int32)

//go:linkname Fn1658 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn1658
func Fn1658(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1668 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1668
func Fn1668(*base.Module, int32)

//go:linkname Fn1681 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1681
func Fn1681(*base.Module, int32, int32)

//go:linkname Fn1683 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1683
func Fn1683(*base.Module, int32, int32)

//go:linkname Fn1687 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1687
func Fn1687(*base.Module, int32, int32) int32

//go:linkname Fn1691 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1691
func Fn1691(*base.Module, int32, int32)

//go:linkname Fn1704 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1704
func Fn1704(*base.Module, int32) int32

//go:linkname Fn1708 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1708
func Fn1708(*base.Module, int32, int32)

//go:linkname Fn1712 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1712
func Fn1712(*base.Module, int32, int32, int32) int32

//go:linkname Fn1715 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1715
func Fn1715(*base.Module, int64, int32, int32) int64

//go:linkname Fn1716 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1716
func Fn1716(*base.Module, int64, int32, int32) int64

//go:linkname Fn1719 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1719
func Fn1719(*base.Module, int32)

//go:linkname Fn1720 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1720
func Fn1720(*base.Module, int32) int32

//go:linkname Fn1724 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1724
func Fn1724(*base.Module, int32) int32

//go:linkname Fn1745 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1745
func Fn1745(*base.Module, int32)

//go:linkname Fn1748 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1748
func Fn1748(*base.Module, int32, int32)

//go:linkname Fn1770 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1770
func Fn1770(*base.Module, int32)

//go:linkname Fn1773 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1773
func Fn1773(*base.Module, int32)

//go:linkname Fn1774 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1774
func Fn1774(*base.Module, int32) int32

//go:linkname Fn1797 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1797
func Fn1797(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn1811 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1811
func Fn1811(*base.Module, int32, int64, int64, int64, int64, int64, int64, int64)

//go:linkname Fn1816 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1816
func Fn1816(*base.Module, int32, int64, int64)

//go:linkname Fn1820 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1820
func Fn1820(*base.Module, int32, int32)

//go:linkname Fn1824 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1824
func Fn1824(*base.Module, int32, int64, int64, int64) int32

//go:linkname Fn1825 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1825
func Fn1825(*base.Module, int32, int64, int64, int64, int64, int64, int64)

//go:linkname Fn1829 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1829
func Fn1829(*base.Module, int32)

//go:linkname Fn1835 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1835
func Fn1835(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn1843 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1843
func Fn1843(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1859 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1859
func Fn1859(*base.Module, int64, int32) int32

//go:linkname Fn1862 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1862
func Fn1862(*base.Module, int32, int64, int32)

//go:linkname Fn1866 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1866
func Fn1866(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1908 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1908
func Fn1908(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1963 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1963
func Fn1963(*base.Module, int32, int32) int32

//go:linkname Fn2009 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2009
func Fn2009(*base.Module, int32, int32, int32)

//go:linkname Fn2010 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2010
func Fn2010(*base.Module, int32, int32)

//go:linkname Fn2012 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2012
func Fn2012(*base.Module, int32, int32, int32) int32

//go:linkname Fn2103 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2103
func Fn2103(*base.Module, int32, int32, int32)

//go:linkname Fn2120 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2120
func Fn2120(*base.Module, int32, int32, int32)

//go:linkname Fn2143 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2143
func Fn2143(*base.Module, int32, int32)

//go:linkname Fn2174 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2174
func Fn2174(*base.Module, int32, int32)

//go:linkname Fn2176 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2176
func Fn2176(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn2180 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2180
func Fn2180(*base.Module, int32, int32) int32

//go:linkname Fn2186 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2186
func Fn2186(*base.Module, int32) int32

//go:linkname Fn2187 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2187
func Fn2187(*base.Module, int32) int32

//go:linkname Fn2203 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2203
func Fn2203(*base.Module, int32, int32) int32

//go:linkname Fn2216 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2216
func Fn2216(*base.Module, int32, int32) int32

//go:linkname Fn2219 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2219
func Fn2219(*base.Module, int32, int32)

//go:linkname Fn2222 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2222
func Fn2222(*base.Module, int32, int32)

//go:linkname Fn2224 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2224
func Fn2224(*base.Module, int32, int32, int32)

//go:linkname Fn2226 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2226
func Fn2226(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2227 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2227
func Fn2227(*base.Module, int32)

//go:linkname Fn2241 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn2241
func Fn2241(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2243 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2243
func Fn2243(*base.Module, int32)

//go:linkname Fn2248 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn2248
func Fn2248(*base.Module, int32, int32)

//go:linkname Fn2257 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2257
func Fn2257(*base.Module, int32)

//go:linkname Fn2267 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2267
func Fn2267(*base.Module, int32, int32)

//go:linkname Fn2269 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2269
func Fn2269(*base.Module, int32)

//go:linkname Fn2294 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2294
func Fn2294(*base.Module, int32, int32, int32)

//go:linkname Fn2298 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2298
func Fn2298(*base.Module, int32, int32)

//go:linkname Fn2309 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2309
func Fn2309(*base.Module, int32, int32)

//go:linkname Fn2364 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2364
func Fn2364(*base.Module, int64, int32) int64

//go:linkname Fn2401 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2401
func Fn2401(*base.Module, int32, int32) int32

//go:linkname Fn2415 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2415
func Fn2415(*base.Module, int32) int32

//go:linkname Fn2432 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2432
func Fn2432(*base.Module, int32)

//go:linkname Fn2434 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2434
func Fn2434(*base.Module, int32, int32) int32

//go:linkname Fn2440 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2440
func Fn2440(*base.Module, int32, int32)

//go:linkname Fn2442 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2442
func Fn2442(*base.Module, int32, int32)

//go:linkname Fn2445 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2445
func Fn2445(*base.Module, int32, int32)

//go:linkname Fn2469 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2469
func Fn2469(*base.Module, int32) int32

//go:linkname Fn2495 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2495
func Fn2495(*base.Module, int32) float64

//go:linkname Fn2498 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2498
func Fn2498(*base.Module, int32) float32

//go:linkname Fn2524 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2524
func Fn2524(*base.Module, int32, int32)

//go:linkname Fn2528 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2528
func Fn2528(*base.Module, int32)

//go:linkname Fn2529 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2529
func Fn2529(*base.Module, int32, int32)

//go:linkname Fn2530 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2530
func Fn2530(*base.Module, int32)

//go:linkname Fn2536 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2536
func Fn2536(*base.Module, int32, int32, int32)

//go:linkname Fn2537 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2537
func Fn2537(*base.Module, int32, int32, int32) int32

//go:linkname Fn2538 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2538
func Fn2538(*base.Module, int32, int32, int32)

//go:linkname Fn2549 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2549
func Fn2549(*base.Module, int32, int32) int32

//go:linkname Fn2554 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2554
func Fn2554(*base.Module, int32, int32)

//go:linkname Fn2558 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2558
func Fn2558(*base.Module, int32, int32) int64

//go:linkname Fn2560 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2560
func Fn2560(*base.Module, int32, int32, int32) int32

//go:linkname Fn2561 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2561
func Fn2561(*base.Module, int64, int64, int32, int32)

//go:linkname Fn2570 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2570
func Fn2570(*base.Module, int32, int32) int32

//go:linkname Fn2573 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2573
func Fn2573(*base.Module, int32, int32)

//go:linkname Fn2579 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2579
func Fn2579(*base.Module, int64, int64, int32, int32)

//go:linkname Fn2593 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2593
func Fn2593(*base.Module, int32, int32) int32

//go:linkname Fn2638 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2638
func Fn2638(*base.Module, int32, int32)

//go:linkname Fn2639 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2639
func Fn2639(*base.Module, int32)

//go:linkname Fn2640 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2640
func Fn2640(*base.Module, int32)

//go:linkname Fn2641 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2641
func Fn2641(*base.Module, int32, int32)

//go:linkname Fn2642 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2642
func Fn2642(*base.Module, int32, int32)

//go:linkname Fn2644 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2644
func Fn2644(*base.Module, int32)

//go:linkname Fn2694 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2694
func Fn2694(*base.Module, int32, int32)

//go:linkname Fn2695 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2695
func Fn2695(*base.Module, int32, int32)

//go:linkname Fn2698 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2698
func Fn2698(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2723 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2723
func Fn2723(*base.Module, int32, int32)

//go:linkname Fn2748 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2748
func Fn2748(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn2758 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2758
func Fn2758(*base.Module, int32)

//go:linkname Fn2759 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2759
func Fn2759(*base.Module, int32)

//go:linkname Fn2828 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2828
func Fn2828(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2857 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2857
func Fn2857(*base.Module, int32, int32)

//go:linkname Fn2860 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2860
func Fn2860(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2861 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2861
func Fn2861(*base.Module, int32)

//go:linkname Fn2875 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2875
func Fn2875(*base.Module, int32) int32

//go:linkname Fn2885 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2885
func Fn2885(*base.Module, int32, int32)

//go:linkname Fn2908 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2908
func Fn2908(*base.Module, int32, int32)

//go:linkname Fn2910 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2910
func Fn2910(*base.Module, int32, int32)

//go:linkname Fn2920 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2920
func Fn2920(*base.Module, int32, int32) int32

//go:linkname Fn2927 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2927
func Fn2927(*base.Module, int32, int32)

//go:linkname Fn2931 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2931
func Fn2931(*base.Module, int32, int32)

//go:linkname Fn2940 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2940
func Fn2940(*base.Module, int32) int32

//go:linkname Fn2954 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2954
func Fn2954(*base.Module, int32, int32)

//go:linkname Fn2957 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2957
func Fn2957(*base.Module, int32) int32

//go:linkname Fn2962 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2962
func Fn2962(*base.Module, int32, int32) int32

//go:linkname Fn2963 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2963
func Fn2963(*base.Module, int32, int32, int32)

//go:linkname Fn2973 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2973
func Fn2973(*base.Module, int32, int32, int32) int32

//go:linkname Fn2977 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2977
func Fn2977(*base.Module, int32, int32)

//go:linkname Fn2988 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2988
func Fn2988(*base.Module, int32, int32, int32)

//go:linkname Fn3033 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3033
func Fn3033(*base.Module, int32, int32, int32) int32

//go:linkname Fn3047 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3047
func Fn3047(*base.Module, int32, int32, int32)

//go:linkname Fn3054 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3054
func Fn3054(*base.Module, int32, int32)

//go:linkname Fn3065 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3065
func Fn3065(*base.Module, int32, int32) int32

//go:linkname Fn3068 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3068
func Fn3068(*base.Module, int32)

//go:linkname Fn3076 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3076
func Fn3076(*base.Module, int32)

//go:linkname Fn3085 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3085
func Fn3085(*base.Module, int32)

//go:linkname Fn3094 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3094
func Fn3094(*base.Module, int32, int32)

//go:linkname Fn3137 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3137
func Fn3137(*base.Module, int32, int32)

//go:linkname Fn3179 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3179
func Fn3179(*base.Module) int32

//go:linkname Fn3180 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3180
func Fn3180(*base.Module, int32)

//go:linkname Fn3192 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3192
func Fn3192(*base.Module, int32) int32

//go:linkname Fn3193 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3193
func Fn3193(*base.Module, int32)

//go:linkname Fn3194 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3194
func Fn3194(*base.Module, int32, int32)

//go:linkname Fn3198 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3198
func Fn3198(*base.Module, int32, int32, int32) int32

//go:linkname Fn3209 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3209
func Fn3209(*base.Module, int32)

//go:linkname Fn3215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3215
func Fn3215(*base.Module, int32, int32) int32

//go:linkname Fn3219 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3219
func Fn3219(*base.Module, int32)

//go:linkname Fn3238 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3238
func Fn3238(*base.Module, int32)

//go:linkname Fn3241 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3241
func Fn3241(*base.Module, int32, int32)

//go:linkname Fn3249 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3249
func Fn3249(*base.Module, int32, int32) int32

//go:linkname Fn3255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3255
func Fn3255(*base.Module, int32)

//go:linkname Fn3257 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3257
func Fn3257(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3259 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3259
func Fn3259(*base.Module, int32, int32)

//go:linkname Fn3272 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3272
func Fn3272(*base.Module, int32)

//go:linkname Fn3292 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3292
func Fn3292(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3298 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3298
func Fn3298(*base.Module, int32, int32, int32) int32

//go:linkname Fn3311 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3311
func Fn3311(*base.Module, int32, int32, int32)

//go:linkname Fn3318 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3318
func Fn3318(*base.Module, int32, int32) int32

//go:linkname Fn3328 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3328
func Fn3328(*base.Module, int32, int32)

//go:linkname Fn3334 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3334
func Fn3334(*base.Module, int32, int32, int32)

//go:linkname Fn3335 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3335
func Fn3335(*base.Module, int32)

//go:linkname Fn3342 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3342
func Fn3342(*base.Module, int32)

//go:linkname Fn3349 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3349
func Fn3349(*base.Module, int32, int32, int32) int32

//go:linkname Fn3351 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3351
func Fn3351(*base.Module, int32)

//go:linkname Fn3356 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3356
func Fn3356(*base.Module, int32)

//go:linkname Fn3357 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3357
func Fn3357(*base.Module, int32)

//go:linkname Fn3358 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3358
func Fn3358(*base.Module, int32)

//go:linkname Fn3360 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3360
func Fn3360(*base.Module, int32, int32) int32

//go:linkname Fn3379 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3379
func Fn3379(*base.Module, int32, int32)

//go:linkname Fn3383 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3383
func Fn3383(*base.Module, int32, int32, int32)

//go:linkname Fn3399 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3399
func Fn3399(*base.Module, int32, int32, int32)

//go:linkname Fn3400 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3400
func Fn3400(*base.Module, int32, int32)

//go:linkname Fn3402 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3402
func Fn3402(*base.Module, int32)

//go:linkname Fn3406 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3406
func Fn3406(*base.Module, int32, int32)

//go:linkname Fn3419 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3419
func Fn3419(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3420 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3420
func Fn3420(*base.Module, int32)

//go:linkname Fn3421 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3421
func Fn3421(*base.Module, int32, int32, int32)

//go:linkname Fn3425 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3425
func Fn3425(*base.Module, int32, int32)

//go:linkname Fn3468 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3468
func Fn3468(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3479 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3479
func Fn3479(*base.Module, int32, int32, int32)

//go:linkname Fn3517 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3517
func Fn3517(*base.Module, int32, int32)

//go:linkname Fn3525 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3525
func Fn3525(*base.Module, int32) int32

//go:linkname Fn3543 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3543
func Fn3543(*base.Module, int32, int32)

//go:linkname Fn3550 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3550
func Fn3550(*base.Module, int32) int32

//go:linkname Fn3551 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3551
func Fn3551(*base.Module, int32) int32

//go:linkname Fn3554 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3554
func Fn3554(*base.Module, int32, int32)

//go:linkname Fn3559 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3559
func Fn3559(*base.Module, int32)

//go:linkname Fn3566 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3566
func Fn3566(*base.Module, int32)

//go:linkname Fn3572 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3572
func Fn3572(*base.Module, int32, int32)

//go:linkname Fn3589 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn3589
func Fn3589(*base.Module, int32) int32

//go:linkname Fn3604 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3604
func Fn3604(*base.Module, int32)

//go:linkname Fn3616 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3616
func Fn3616(*base.Module, int32)

//go:linkname Fn3617 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3617
func Fn3617(*base.Module, int32)

//go:linkname Fn3618 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3618
func Fn3618(*base.Module, int32)

//go:linkname Fn3619 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3619
func Fn3619(*base.Module, int32)

//go:linkname Fn3620 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3620
func Fn3620(*base.Module, int32)

//go:linkname Fn3621 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3621
func Fn3621(*base.Module, int32) int32

//go:linkname Fn3626 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3626
func Fn3626(*base.Module, int32)

//go:linkname Fn3627 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3627
func Fn3627(*base.Module, int32, int32, int32)

//go:linkname Fn3628 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn3628
func Fn3628(*base.Module, int32)

//go:linkname Fn3643 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3643
func Fn3643(*base.Module, int32, int32) int32

//go:linkname Fn3652 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3652
func Fn3652(*base.Module, int32, int32)

//go:linkname Fn3678 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3678
func Fn3678(*base.Module, int32, int32)

//go:linkname Fn3683 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3683
func Fn3683(*base.Module, int32, int32) int32

//go:linkname Fn3692 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3692
func Fn3692(*base.Module, int32, int32)

//go:linkname Fn3707 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3707
func Fn3707(*base.Module, int32, int32)

//go:linkname Fn3711 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3711
func Fn3711(*base.Module, int32, int32)

//go:linkname Fn3716 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3716
func Fn3716(*base.Module, int32) int32

//go:linkname Fn3730 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3730
func Fn3730(*base.Module, int32, int32)

//go:linkname Fn3743 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3743
func Fn3743(*base.Module, int32) int32

//go:linkname Fn3752 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3752
func Fn3752(*base.Module, int32, int32)

//go:linkname Fn3772 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3772
func Fn3772(*base.Module, int32)

//go:linkname Fn3774 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3774
func Fn3774(*base.Module, int32, int32, int32)

//go:linkname Fn3775 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3775
func Fn3775(*base.Module, int32)

//go:linkname Fn3814 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3814
func Fn3814(*base.Module, int32, int32)

//go:linkname Fn3815 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3815
func Fn3815(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3820 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3820
func Fn3820(*base.Module, int32, int32) int32

//go:linkname Fn3839 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn3839
func Fn3839(*base.Module, int32, int32, int32) int32

//go:linkname Fn3842 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3842
func Fn3842(*base.Module, int32)

//go:linkname Fn3843 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3843
func Fn3843(*base.Module, int32)

//go:linkname Fn3844 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3844
func Fn3844(*base.Module, int32) int32

//go:linkname Fn3845 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3845
func Fn3845(*base.Module, int32) int32

//go:linkname Fn3847 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3847
func Fn3847(*base.Module, int32, int32) int32

//go:linkname Fn3860 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3860
func Fn3860(*base.Module, int32, int32, int32)

//go:linkname Fn3875 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3875
func Fn3875(*base.Module, int32) int32

//go:linkname Fn3921 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3921
func Fn3921(*base.Module, int32, int32) int32

//go:linkname Fn3947 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3947
func Fn3947(*base.Module, int32) int32

//go:linkname Fn3969 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3969
func Fn3969(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3987 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3987
func Fn3987(*base.Module, int32, int32)

//go:linkname Fn3989 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3989
func Fn3989(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3993 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3993
func Fn3993(*base.Module, int32, int32, int32) int32

//go:linkname Fn3999 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn3999
func Fn3999(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4013 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4013
func Fn4013(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4014 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4014
func Fn4014(*base.Module, int32, int32) int32

//go:linkname Fn4057 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4057
func Fn4057(*base.Module, int32, int32) int32

//go:linkname Fn4060 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4060
func Fn4060(*base.Module, int32, int32, int32)

//go:linkname Fn4061 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4061
func Fn4061(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4066 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4066
func Fn4066(*base.Module, int32) int32

//go:linkname Fn4071 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4071
func Fn4071(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4078 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4078
func Fn4078(*base.Module, int32, int32) int32

//go:linkname Fn4079 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4079
func Fn4079(*base.Module, int32) int32

//go:linkname Fn4084 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4084
func Fn4084(*base.Module, int32, int32, int32)

//go:linkname Fn4088 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4088
func Fn4088(*base.Module, int32, int32, int32)

//go:linkname Fn4094 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4094
func Fn4094(*base.Module, int32) int32

//go:linkname Fn4123 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4123
func Fn4123(*base.Module, int64, int32, int32) int64

//go:linkname Fn4134 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4134
func Fn4134(*base.Module, int32, int32) int32

//go:linkname Fn4135 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4135
func Fn4135(*base.Module, int32) int32

//go:linkname Fn4138 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4138
func Fn4138(*base.Module, int32, int32)

//go:linkname Fn4140 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4140
func Fn4140(*base.Module, int32)

//go:linkname Fn4143 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4143
func Fn4143(*base.Module, int32) int32

//go:linkname Fn4157 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4202 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4202
func Fn4202(*base.Module, int32) int32

//go:linkname Fn4244 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4244
func Fn4244(*base.Module, int32)

//go:linkname Fn4249 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4249
func Fn4249(*base.Module, int32, int32, int32)

//go:linkname Fn4255 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4255
func Fn4255(*base.Module, int32, int32) int32

//go:linkname Fn4256 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4256
func Fn4256(*base.Module, int32, int32) int32

//go:linkname Fn4257 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4257
func Fn4257(*base.Module, int32, int32) int32

//go:linkname Fn4265 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4265
func Fn4265(*base.Module, int32) int32

//go:linkname Fn4266 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn4266
func Fn4266(*base.Module, int32) int32

//go:linkname Fn4294 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4294
func Fn4294(*base.Module, int32) int32

//go:linkname Fn4306 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4306
func Fn4306(*base.Module, int32) int32

//go:linkname Fn4307 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4307
func Fn4307(*base.Module, int32) int32

//go:linkname Fn4309 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4309
func Fn4309(*base.Module, int32) int32

//go:linkname Fn4310 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4310
func Fn4310(*base.Module, int32) int32

//go:linkname Fn4319 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4319
func Fn4319(*base.Module, int32) int32

//go:linkname Fn4334 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4334
func Fn4334(*base.Module, int32, int32, int32) int32

//go:linkname Fn4336 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4336
func Fn4336(*base.Module, int32) int32

//go:linkname Fn4341 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4341
func Fn4341(*base.Module, int32, int32)

//go:linkname Fn4345 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4345
func Fn4345(*base.Module, int32) int32

//go:linkname Fn4349 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4349
func Fn4349(*base.Module, int32, int32, int32)

//go:linkname Fn4351 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4351
func Fn4351(*base.Module, int32) int32

//go:linkname Fn4359 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4359
func Fn4359(*base.Module, int32) int32

//go:linkname Fn4384 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4384
func Fn4384(*base.Module, int32)

//go:linkname Fn4421 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4421
func Fn4421(*base.Module, int32)

//go:linkname Fn4423 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4423
func Fn4423(*base.Module, int32) int32

//go:linkname Fn4447 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4447
func Fn4447(*base.Module, int32)

//go:linkname Fn4473 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4473
func Fn4473(*base.Module, int32, int32)

//go:linkname Fn4478 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4478
func Fn4478(*base.Module, int32)

//go:linkname Fn4502 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4502
func Fn4502(*base.Module, int32, int32)

//go:linkname Fn4544 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4544
func Fn4544(*base.Module, int32) int32

//go:linkname Fn4609 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4609
func Fn4609(*base.Module, int32)

//go:linkname Fn4684 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4684
func Fn4684(*base.Module, int32)

//go:linkname Fn4691 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4691
func Fn4691(*base.Module, int32)

//go:linkname Fn4775 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4775
func Fn4775(*base.Module, int32)

//go:linkname Fn4799 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4799
func Fn4799(*base.Module, int32, int32, int32)

//go:linkname Fn4806 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4806
func Fn4806(*base.Module, int32)

//go:linkname Fn4813 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn4813
func Fn4813(*base.Module, int32, int32, int32)

//go:linkname Fn4842 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4842
func Fn4842(*base.Module, int32, int32)

//go:linkname Fn4882 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4882
func Fn4882(*base.Module, int32, int32)

//go:linkname Fn4885 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4885
func Fn4885(*base.Module, int32, int32)

//go:linkname Fn4886 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4886
func Fn4886(*base.Module, int32, int32)

//go:linkname Fn4887 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4887
func Fn4887(*base.Module, int32, int32)

//go:linkname Fn4952 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4952
func Fn4952(*base.Module, int32, int32)

//go:linkname Fn4978 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4978
func Fn4978(*base.Module, int32)

//go:linkname Fn5028 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5028
func Fn5028(*base.Module, int32)

//go:linkname Fn5030 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5030
func Fn5030(*base.Module, int32)

//go:linkname Fn5033 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5033
func Fn5033(*base.Module, int64, int32, int32) int64

//go:linkname Fn5040 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5040
func Fn5040(*base.Module, int32, int32)

//go:linkname Fn5041 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5041
func Fn5041(*base.Module, int32, int32) int32

//go:linkname Fn5056 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5056
func Fn5056(*base.Module, int32, int32, int32) int32

//go:linkname Fn5186 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5186
func Fn5186(*base.Module, int32) int32

//go:linkname Fn5276 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5276
func Fn5276(*base.Module, int32) int32

//go:linkname Fn5294 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5294
func Fn5294(*base.Module, int32)

//go:linkname Fn5324 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5324
func Fn5324(*base.Module, int32, int32)

//go:linkname Fn5326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5326
func Fn5326(*base.Module, int32, int32)

//go:linkname Fn5329 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5329
func Fn5329(*base.Module, int32, int32, int32) int32

//go:linkname Fn5334 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5334
func Fn5334(*base.Module, int32, int32) int32

//go:linkname Fn5372 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5372
func Fn5372(*base.Module, int32, int32) int32

//go:linkname Fn5375 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5375
func Fn5375(*base.Module, int32)

//go:linkname Fn5376 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5376
func Fn5376(*base.Module, int32)

//go:linkname Fn5400 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5400
func Fn5400(*base.Module, int32, int32)

//go:linkname Fn5405 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5405
func Fn5405(*base.Module, int32, int32) int32

//go:linkname Fn5454 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn5454
func Fn5454(*base.Module, int32, int32)

//go:linkname Fn5463 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5463
func Fn5463(*base.Module, int32, int32, int32)

//go:linkname Fn5466 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5466
func Fn5466(*base.Module, int32)

//go:linkname Fn5484 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5484
func Fn5484(*base.Module, int32) int32

//go:linkname Fn5485 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5485
func Fn5485(*base.Module, int32, int32) int32

//go:linkname Fn5486 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5486
func Fn5486(*base.Module, int32, int32) int32

//go:linkname Fn5488 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5488
func Fn5488(*base.Module, int32, int32, int32) int32

//go:linkname Fn5489 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5489
func Fn5489(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5554 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5554
func Fn5554(*base.Module, int32)

//go:linkname Fn5561 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5561
func Fn5561(*base.Module, int32)

//go:linkname Fn5564 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5564
func Fn5564(*base.Module, int32)

//go:linkname Fn5577 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5577
func Fn5577(*base.Module, int32) int32

//go:linkname Fn5579 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5579
func Fn5579(*base.Module, int32, int32, int32)

//go:linkname Fn5582 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5582
func Fn5582(*base.Module, int32, int32)

//go:linkname Fn5583 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn5583
func Fn5583(*base.Module, int32, int32)

//go:linkname Fn5689 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5689
func Fn5689(*base.Module, int32)

//go:linkname Fn5692 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5692
func Fn5692(*base.Module, int32, int32) int32

//go:linkname Fn5706 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5706
func Fn5706(*base.Module, int32) int32

//go:linkname Fn5712 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn5712
func Fn5712(*base.Module, int32) int32

//go:linkname Fn5721 github.com/tyzerrr/spanneranalyzerwasm2go/p3.Fn5721
func Fn5721(*base.Module, int32, int32, int32) int32

//go:linkname Fn5783 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5783
func Fn5783(*base.Module, int32, int32) int32

//go:linkname Fn5806 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5806
func Fn5806(*base.Module, int32)

//go:linkname Fn5843 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5843
func Fn5843(*base.Module, int32, int32, int32)

//go:linkname Fn5845 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5845
func Fn5845(*base.Module, int32, int32) int32

//go:linkname Fn5862 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5862
func Fn5862(*base.Module, int32, int32)

//go:linkname Fn5865 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn5865
func Fn5865(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5870 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5870
func Fn5870(*base.Module, int32, int32) int32

//go:linkname Fn5882 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5882
func Fn5882(*base.Module) int32

//go:linkname Fn5884 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5884
func Fn5884(*base.Module) int32

//go:linkname Fn5892 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5892
func Fn5892(*base.Module, int32, int32) int32

//go:linkname Fn5900 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5900
func Fn5900(*base.Module, int32, int32, int32)

//go:linkname Fn5902 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5902
func Fn5902(*base.Module, int32, int32, int32) int32

//go:linkname Fn5912 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5912
func Fn5912(*base.Module, int32)

//go:linkname Fn5915 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5915
func Fn5915(*base.Module, int32, int32)

//go:linkname Fn5940 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5940
func Fn5940(*base.Module, int32) int32

//go:linkname Fn5971 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5971
func Fn5971(*base.Module, int32) int32

//go:linkname Fn6006 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6006
func Fn6006(*base.Module, int32, int32) int32

//go:linkname Fn6028 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6028
func Fn6028(*base.Module, int32) int32

//go:linkname Fn6036 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6036
func Fn6036(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6042 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6042
func Fn6042(*base.Module, int32)

//go:linkname Fn6046 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6046
func Fn6046(*base.Module, int32, int32) int32

//go:linkname Fn6047 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6047
func Fn6047(*base.Module, int32, int32) int32

//go:linkname Fn6048 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn6048
func Fn6048(*base.Module, int32)

//go:linkname Fn6054 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6054
func Fn6054(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6070 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6070
func Fn6070(*base.Module, int32, int32)

//go:linkname Fn6129 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6129
func Fn6129(*base.Module, int32)

//go:linkname Fn6152 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6152
func Fn6152(*base.Module, int32, int32)

//go:linkname Fn6244 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6244
func Fn6244(*base.Module, int32, int32, int32)

//go:linkname Fn6285 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn6285
func Fn6285(*base.Module, int32, int32, int32)

//go:linkname Fn6296 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6296
func Fn6296(*base.Module, int32)

//go:linkname Fn6327 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6327
func Fn6327(*base.Module, int32, int32)

//go:linkname Fn6364 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6364
func Fn6364(*base.Module, int32, int32, int32)

//go:linkname Fn6413 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6413
func Fn6413(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6461 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6461
func Fn6461(*base.Module, int32, int32)

//go:linkname Fn6473 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6473
func Fn6473(*base.Module, int32, int32)

//go:linkname Fn6475 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6475
func Fn6475(*base.Module, int32)

//go:linkname Fn6479 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn6479
func Fn6479(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6480 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6480
func Fn6480(*base.Module, int32) int32

//go:linkname Fn6485 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6485
func Fn6485(*base.Module, int32, int32)

//go:linkname Fn6492 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6492
func Fn6492(*base.Module, int32, int32) int32

//go:linkname Fn6529 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6529
func Fn6529(*base.Module, int32, int32)

//go:linkname Fn6530 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6530
func Fn6530(*base.Module, int32, int32)

//go:linkname Fn6533 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6533
func Fn6533(*base.Module, int32)

//go:linkname Fn6539 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6539
func Fn6539(*base.Module, int32)

//go:linkname Fn6543 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6543
func Fn6543(*base.Module, int32)

//go:linkname Fn6556 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6556
func Fn6556(*base.Module, int32)

//go:linkname Fn6557 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6557
func Fn6557(*base.Module, int32, int32)

//go:linkname Fn6565 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6565
func Fn6565(*base.Module, int32, int32, int32)

//go:linkname Fn6612 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6612
func Fn6612(*base.Module, int32, int32, int32)

//go:linkname Fn6614 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6614
func Fn6614(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6618 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6618
func Fn6618(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6623 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6623
func Fn6623(*base.Module, int32, int32, int64) int32

//go:linkname Fn6646 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6646
func Fn6646(*base.Module, int32, int32, int32) int32

//go:linkname Fn6656 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6656
func Fn6656(*base.Module, int32, int32, int32)

//go:linkname Fn6677 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6677
func Fn6677(*base.Module, int32, int32, int32)

//go:linkname Fn6678 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6678
func Fn6678(*base.Module, int32, int32, int32)

//go:linkname Fn6688 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6688
func Fn6688(*base.Module, int32, int32) int32

//go:linkname Fn6756 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6756
func Fn6756(*base.Module, int32, int32)

//go:linkname Fn6766 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6766
func Fn6766(*base.Module, int32, int32)

//go:linkname Fn6767 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6767
func Fn6767(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6768 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6768
func Fn6768(*base.Module, int32, int32)

//go:linkname Fn6841 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6841
func Fn6841(*base.Module, int32, int32, int32)

//go:linkname Fn6855 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6855
func Fn6855(*base.Module, int32, int32)

//go:linkname Fn6863 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6863
func Fn6863(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6867 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6867
func Fn6867(*base.Module, int32, int32, int32)

//go:linkname Fn6899 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6899
func Fn6899(*base.Module, int32, int32)

//go:linkname Fn6915 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6915
func Fn6915(*base.Module, int32) int32

//go:linkname Fn6922 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6922
func Fn6922(*base.Module, int32, int32, int32)

//go:linkname Fn6923 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6923
func Fn6923(*base.Module, int32, int32, int32)

//go:linkname Fn6925 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6925
func Fn6925(*base.Module, int64, int64, int32, int32)

//go:linkname Fn6926 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6926
func Fn6926(*base.Module, int64, int64, int32, int32)

//go:linkname Fn6927 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6927
func Fn6927(*base.Module, int64, int64, int32, int32)

//go:linkname Fn6931 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6931
func Fn6931(*base.Module, int32, int32, int32)

//go:linkname Fn6937 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6937
func Fn6937(*base.Module, int32, int64)

//go:linkname Fn6978 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn6978
func Fn6978(*base.Module, int32)

//go:linkname Fn7007 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7007
func Fn7007(*base.Module, int32) int32

//go:linkname Fn7009 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7009
func Fn7009(*base.Module, int32, int32)

//go:linkname Fn7012 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7012
func Fn7012(*base.Module, int32)

//go:linkname Fn7027 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7027
func Fn7027(*base.Module, int32) int32

//go:linkname Fn7045 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7045
func Fn7045(*base.Module, int32, int32) int32

//go:linkname Fn7051 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7051
func Fn7051(*base.Module, int32) int32

//go:linkname Fn7076 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn7076
func Fn7076(*base.Module, int32) int32

//go:linkname Fn7092 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7092
func Fn7092(*base.Module, int32, int32)

//go:linkname Fn7094 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7094
func Fn7094(*base.Module, int32)

//go:linkname Fn7096 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7096
func Fn7096(*base.Module, int32) int32

//go:linkname Fn7098 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7098
func Fn7098(*base.Module, int32) int32

//go:linkname Fn7104 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7104
func Fn7104(*base.Module, int32) int32

//go:linkname Fn7113 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7113
func Fn7113(*base.Module, int32)

//go:linkname Fn7137 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7137
func Fn7137(*base.Module, int32, int32, int32) int32

//go:linkname Fn7139 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7139
func Fn7139(*base.Module, int32) int32

//go:linkname Fn7152 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7152
func Fn7152(*base.Module, int32) int32

//go:linkname Fn7153 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7153
func Fn7153(*base.Module, int32)

//go:linkname Fn7171 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7171
func Fn7171(*base.Module, int32)

//go:linkname Fn7172 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7172
func Fn7172(*base.Module, int32, int32, int32) int32

//go:linkname Fn7181 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7181
func Fn7181(*base.Module, int32, int32)

//go:linkname Fn7185 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7185
func Fn7185(*base.Module, int32)

//go:linkname Fn7186 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7186
func Fn7186(*base.Module, int32, int32, int32) int32

//go:linkname Fn7187 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7187
func Fn7187(*base.Module, int32, int32) int32

//go:linkname Fn7264 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn7264
func Fn7264(*base.Module, int32)

//go:linkname Fn7277 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7277
func Fn7277(*base.Module, int32)

//go:linkname Fn7296 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7296
func Fn7296(*base.Module, int32)

//go:linkname Fn7314 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7314
func Fn7314(*base.Module, int32)

//go:linkname Fn7326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7326
func Fn7326(*base.Module, int32) int32

//go:linkname Fn7379 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7379
func Fn7379(*base.Module, int32)

//go:linkname Fn7432 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7432
func Fn7432(*base.Module, int32)

//go:linkname Fn7463 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7463
func Fn7463(*base.Module, int32) int32

//go:linkname Fn7464 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7464
func Fn7464(*base.Module, int32) int32

//go:linkname Fn7492 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7492
func Fn7492(*base.Module, int32) int32

//go:linkname Fn7494 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn7494
func Fn7494(*base.Module, int32) int32

//go:linkname Fn7502 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7502
func Fn7502(*base.Module, int32)

//go:linkname Fn7557 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7557
func Fn7557(*base.Module, int32) int32

//go:linkname Fn7565 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn7565
func Fn7565(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7580 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn7580
func Fn7580(*base.Module, int32, int32)

//go:linkname Fn7601 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7601
func Fn7601(*base.Module, int32, int32) int32

//go:linkname Fn7606 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7606
func Fn7606(*base.Module, int32, int32)

//go:linkname Fn7619 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7619
func Fn7619(*base.Module, int32)

//go:linkname Fn7630 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7630
func Fn7630(*base.Module, int32, int32)

//go:linkname Fn7639 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7639
func Fn7639(*base.Module, int32) int32

//go:linkname Fn9250 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn9250
func Fn9250(*base.Module, int32, int32)

//go:linkname Fn9314 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn9314
func Fn9314(*base.Module, int32, int32)

//go:linkname Fn9411 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9411
func Fn9411(*base.Module, int32, int32, int32)

//go:linkname Fn9415 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9415
func Fn9415(*base.Module, int32, int32, int32)

//go:linkname Fn9416 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9416
func Fn9416(*base.Module, int32, int32)

//go:linkname Fn9442 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9442
func Fn9442(*base.Module, int32, int32, int32)

//go:linkname Fn9472 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9472
func Fn9472(*base.Module, int32, int32)

//go:linkname Fn9844 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9844
func Fn9844(*base.Module, int32, int32, int32)

//go:linkname Fn9849 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9849
func Fn9849(*base.Module, int32, int32, int32)

//go:linkname Fn9852 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9852
func Fn9852(*base.Module, int32, int32, int32) int32

//go:linkname Fn9870 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn9870
func Fn9870(*base.Module, int32, int32, int32) int32

//go:linkname Fn9875 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9875
func Fn9875(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9877 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9877
func Fn9877(*base.Module, int32)

//go:linkname Fn9998 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9998
func Fn9998(*base.Module, int32) int32

//go:linkname Fn10000 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10000
func Fn10000(*base.Module, int32)

//go:linkname Fn10001 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10001
func Fn10001(*base.Module, int32)

//go:linkname Fn10002 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10002
func Fn10002(*base.Module, int32)

//go:linkname Fn10024 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10024
func Fn10024(*base.Module, int32, int32, int32)

//go:linkname Fn10037 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10037
func Fn10037(*base.Module, int32, int32, int32)

//go:linkname Fn10055 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10055
func Fn10055(*base.Module, int32)

//go:linkname Fn10107 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10107
func Fn10107(*base.Module, int32)

//go:linkname Fn10128 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10128
func Fn10128(*base.Module, int32, int32)

//go:linkname Fn10141 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10141
func Fn10141(*base.Module, int32, int32)

//go:linkname Fn10142 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10142
func Fn10142(*base.Module, int32, int32, int32)

//go:linkname Fn10161 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10161
func Fn10161(*base.Module, int32) int32

//go:linkname Fn10189 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10189
func Fn10189(*base.Module, int64, int32, int32)

//go:linkname Fn10192 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10192
func Fn10192(*base.Module, int32, int32)

//go:linkname Fn10224 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10224
func Fn10224(*base.Module, int32, int32) int32

//go:linkname Fn10248 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10248
func Fn10248(*base.Module, int32)

//go:linkname Fn10261 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10261
func Fn10261(*base.Module, int32, int32, int32) int32

//go:linkname Fn10263 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10263
func Fn10263(*base.Module, int32, int32) int32

//go:linkname Fn10267 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10267
func Fn10267(*base.Module, int32) int32

//go:linkname Fn10268 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10268
func Fn10268(*base.Module, int32)

//go:linkname Fn10270 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10270
func Fn10270(*base.Module, int32) int32

//go:linkname Fn10277 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10277
func Fn10277(*base.Module, int32) int32

//go:linkname Fn10302 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn10302
func Fn10302(*base.Module, int32, int32) int32

//go:linkname Fn10312 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10312
func Fn10312(*base.Module, int32) int32

//go:linkname Fn10316 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10316
func Fn10316(*base.Module, int32, int32, int32) int32

//go:linkname Fn10317 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10317
func Fn10317(*base.Module, int32, int32, int32) int32

//go:linkname Fn10318 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10318
func Fn10318(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10323 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10323
func Fn10323(*base.Module, int32, int32)

//go:linkname Fn10327 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10327
func Fn10327(*base.Module, int32, int32) int32

//go:linkname Fn10331 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10331
func Fn10331(*base.Module, int32) int32

//go:linkname Fn10339 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10339
func Fn10339(*base.Module, int32, int32, int32) int32

//go:linkname Fn10340 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10340
func Fn10340(*base.Module, int32, int32, int32)

//go:linkname Fn10351 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10351
func Fn10351(*base.Module, int32)

//go:linkname Fn10353 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10353
func Fn10353(*base.Module, int32) int32

//go:linkname Fn10373 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10373
func Fn10373(*base.Module, int32) int32

//go:linkname Fn10401 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10401
func Fn10401(*base.Module, int32) int32

//go:linkname Fn10407 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10407
func Fn10407(*base.Module, int32) int32

//go:linkname Fn10518 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn10518
func Fn10518(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10556 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10556
func Fn10556(*base.Module, int32, int32)

//go:linkname Fn10625 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10625
func Fn10625(*base.Module, int32)

//go:linkname Fn10646 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10646
func Fn10646(*base.Module, int32)

//go:linkname Fn10653 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10653
func Fn10653(*base.Module, int32) int32

//go:linkname Fn10661 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10661
func Fn10661(*base.Module, int32)

//go:linkname Fn10662 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn10662
func Fn10662(*base.Module, int32)

//go:linkname Fn10666 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10666
func Fn10666(*base.Module, int32, int32)

//go:linkname Fn10673 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10673
func Fn10673(*base.Module, int32) int32

//go:linkname Fn10676 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10676
func Fn10676(*base.Module, int64, int32) int64

//go:linkname Fn10677 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10677
func Fn10677(*base.Module, int32, int32)

//go:linkname Fn10705 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10705
func Fn10705(*base.Module, int32, int32)

//go:linkname Fn10796 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10796
func Fn10796(*base.Module, int32) int32

//go:linkname Fn10799 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10799
func Fn10799(*base.Module, int32)

//go:linkname Fn10805 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10805
func Fn10805(*base.Module, int32, int32) int32

//go:linkname Fn10810 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10810
func Fn10810(*base.Module, int32, int32) int32

//go:linkname Fn10811 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10811
func Fn10811(*base.Module, int32, int32) int32

//go:linkname Fn10813 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10813
func Fn10813(*base.Module, int32) int32

//go:linkname Fn10820 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10820
func Fn10820(*base.Module, int32, int32)

//go:linkname Fn10828 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10828
func Fn10828(*base.Module, int32)

//go:linkname Fn10829 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10829
func Fn10829(*base.Module, int32)

//go:linkname Fn10850 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10850
func Fn10850(*base.Module, int32, int32)

//go:linkname Fn10853 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10853
func Fn10853(*base.Module, int32) int32

//go:linkname Fn10901 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10901
func Fn10901(*base.Module, int32) int32

//go:linkname Fn10916 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10916
func Fn10916(*base.Module, int32) int32

//go:linkname Fn10927 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10927
func Fn10927(*base.Module, int32) int32

//go:linkname Fn10930 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10930
func Fn10930(*base.Module, int32) int32

//go:linkname Fn10951 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10951
func Fn10951(*base.Module, int32) int32

//go:linkname Fn10952 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10952
func Fn10952(*base.Module, int32) int32

//go:linkname Fn10959 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10959
func Fn10959(*base.Module, int32) int32

//go:linkname Fn11011 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11011
func Fn11011(*base.Module, int32, int32) int32

//go:linkname Fn11107 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11107
func Fn11107(*base.Module, int32)

//go:linkname Fn11140 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11140
func Fn11140(*base.Module, int32)

//go:linkname Fn11149 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11149
func Fn11149(*base.Module, int32)

//go:linkname Fn11152 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11152
func Fn11152(*base.Module, int32)

//go:linkname Fn11159 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11159
func Fn11159(*base.Module, int32)

//go:linkname Fn11221 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11221
func Fn11221(*base.Module, int32) int32

//go:linkname Fn11223 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11223
func Fn11223(*base.Module, int32, int32)

//go:linkname Fn11227 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11227
func Fn11227(*base.Module, int32) int32

//go:linkname Fn11256 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11256
func Fn11256(*base.Module, int32) int32

//go:linkname Fn11282 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11282
func Fn11282(*base.Module, int32, int32) int32

//go:linkname Fn11286 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11286
func Fn11286(*base.Module, int32, int32, int32)

//go:linkname Fn11292 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11292
func Fn11292(*base.Module, int32, int32) int32

//go:linkname Fn11297 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11297
func Fn11297(*base.Module, int32, int32, int32) int32

//go:linkname Fn11302 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11302
func Fn11302(*base.Module, int32, int32, int32) int32

//go:linkname Fn11304 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11304
func Fn11304(*base.Module, int32, int32, int32) int32

//go:linkname Fn11306 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11306
func Fn11306(*base.Module, int32, int32, int32) int32

//go:linkname Fn11311 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11311
func Fn11311(*base.Module, int32, int32, int32) int32

//go:linkname Fn11312 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11312
func Fn11312(*base.Module, int32, int32, int32)

//go:linkname Fn11313 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11313
func Fn11313(*base.Module, int32, int32, int32) int32

//go:linkname Fn11319 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11319
func Fn11319(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11323 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11323
func Fn11323(*base.Module, int32, int32)

//go:linkname Fn11331 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11331
func Fn11331(*base.Module, int32, int32, int32) int32

//go:linkname Fn11334 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11334
func Fn11334(*base.Module, int32)

//go:linkname Fn11335 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11335
func Fn11335(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11337 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11337
func Fn11337(*base.Module, int32, int32, int32)

//go:linkname Fn11339 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn11339
func Fn11339(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11389 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11389
func Fn11389(*base.Module, int32, int32, int32) int32

//go:linkname Fn11398 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11398
func Fn11398(*base.Module, int32, int32)

//go:linkname Fn11411 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11411
func Fn11411(*base.Module, int32, int32, int32) int32

//go:linkname Fn11429 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11429
func Fn11429(*base.Module, int32, int32, int32) int32

//go:linkname Fn11437 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11437
func Fn11437(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11438 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11438
func Fn11438(*base.Module, int32, int32) int32

//go:linkname Fn11464 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11464
func Fn11464(*base.Module, int32)

//go:linkname Fn11467 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11467
func Fn11467(*base.Module, int32)

//go:linkname Fn11489 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11489
func Fn11489(*base.Module, int32, int32, int32)

//go:linkname Fn11490 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11490
func Fn11490(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11495 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11495
func Fn11495(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11519 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11519
func Fn11519(*base.Module, int32) int32

//go:linkname Fn11539 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11539
func Fn11539(*base.Module, int32)

//go:linkname Fn11547 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11547
func Fn11547(*base.Module, int32) int32

//go:linkname Fn11555 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11555
func Fn11555(*base.Module, int32) int32

//go:linkname Fn11557 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11557
func Fn11557(*base.Module, int32, int32)

//go:linkname Fn11560 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11560
func Fn11560(*base.Module, int32, int32, int32) int32

//go:linkname Fn11561 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11561
func Fn11561(*base.Module, int32, int32, int32) int32

//go:linkname Fn11562 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11562
func Fn11562(*base.Module, int32, int32, int32)

//go:linkname Fn11566 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11566
func Fn11566(*base.Module, int32) int32

//go:linkname Fn11567 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11567
func Fn11567(*base.Module, int32, int32) int32

//go:linkname Fn11568 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11568
func Fn11568(*base.Module, int32) int32

//go:linkname Fn11574 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn11574
func Fn11574(*base.Module, int32)

//go:linkname Fn11578 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11578
func Fn11578(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11580 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11580
func Fn11580(*base.Module, int32, int32)

//go:linkname Fn11581 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11581
func Fn11581(*base.Module, int32, int32, int32)

//go:linkname Fn11582 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11582
func Fn11582(*base.Module, int32, int32) int32

//go:linkname Fn11584 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11584
func Fn11584(*base.Module, int32) int32

//go:linkname Fn11586 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11586
func Fn11586(*base.Module, int64, int32, int32) int64

//go:linkname Fn11590 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11590
func Fn11590(*base.Module, int32) int32

//go:linkname Fn11594 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11594
func Fn11594(*base.Module, int32, int32)

//go:linkname Fn11595 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11595
func Fn11595(*base.Module, int32, int32)

//go:linkname Fn11598 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11598
func Fn11598(*base.Module, int32, int32)

//go:linkname Fn11600 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11600
func Fn11600(*base.Module, int32, int32)

//go:linkname Fn11602 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn11602
func Fn11602(*base.Module, int32) int32

//go:linkname Fn11603 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11603
func Fn11603(*base.Module, int32, int32, int32) int32

//go:linkname Fn11621 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11621
func Fn11621(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11690 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11690
func Fn11690(*base.Module, int32, int32)

//go:linkname Fn11691 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11691
func Fn11691(*base.Module, int32) int32

//go:linkname Fn11696 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11696
func Fn11696(*base.Module, int32, int32)

//go:linkname Fn11699 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11699
func Fn11699(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11700 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11700
func Fn11700(*base.Module, int32) int32

//go:linkname Fn11701 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11701
func Fn11701(*base.Module, int32, int32)

//go:linkname Fn11702 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11702
func Fn11702(*base.Module, int32, int32, int32)

//go:linkname Fn11724 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11724
func Fn11724(*base.Module, int32, int32, int32)

//go:linkname Fn11732 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11732
func Fn11732(*base.Module, int32) int32

//go:linkname Fn11750 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11750
func Fn11750(*base.Module, int32)

//go:linkname Fn11758 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11758
func Fn11758(*base.Module, int32, int32)

//go:linkname Fn11810 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11810
func Fn11810(*base.Module, int32) int32

//go:linkname Fn11811 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11811
func Fn11811(*base.Module, int32, int32)

//go:linkname Fn11819 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11819
func Fn11819(*base.Module, int32, int32) int32

//go:linkname Fn11821 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11821
func Fn11821(*base.Module, int32, int32) int32

//go:linkname Fn11825 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11825
func Fn11825(*base.Module, int64, int32, int32, int32) int32

//go:linkname Fn11828 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11828
func Fn11828(*base.Module, int32, int32) int32

//go:linkname Fn11831 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11831
func Fn11831(*base.Module, int32, int32, int32) int32

//go:linkname Fn11832 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11832
func Fn11832(*base.Module, int32) int32

//go:linkname Fn11866 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11866
func Fn11866(*base.Module, int32, int32, int32)

//go:linkname Fn11871 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11871
func Fn11871(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11882 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11882
func Fn11882(*base.Module, int32)

//go:linkname Fn11883 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11883
func Fn11883(*base.Module, int32)

//go:linkname Fn11886 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11886
func Fn11886(*base.Module, int32, int32) int32

//go:linkname Fn11890 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11890
func Fn11890(*base.Module, int32)

//go:linkname Fn11892 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11892
func Fn11892(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11899 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11899
func Fn11899(*base.Module, int32)

//go:linkname Fn11900 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn11900
func Fn11900(*base.Module, int32, int32, int32)

//go:linkname Fn11909 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11909
func Fn11909(*base.Module, int32, int32)

//go:linkname Fn11910 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11910
func Fn11910(*base.Module, int32, int32) int32

//go:linkname Fn11911 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11911
func Fn11911(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11915 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11915
func Fn11915(*base.Module, int32) int32

//go:linkname Fn11917 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11917
func Fn11917(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11922 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11922
func Fn11922(*base.Module, int32)

//go:linkname Fn11923 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11923
func Fn11923(*base.Module, int32)

//go:linkname Fn11926 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11926
func Fn11926(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11928 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11928
func Fn11928(*base.Module, int32, int32, int32)

//go:linkname Fn11952 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11952
func Fn11952(*base.Module, int32, int32, int32, int64, int32, int64) int32

//go:linkname Fn11984 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11984
func Fn11984(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11987 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11987
func Fn11987(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12051 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12051
func Fn12051(*base.Module, int32, int32, int32) int32

//go:linkname Fn12052 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12052
func Fn12052(*base.Module, int32, int32)

//go:linkname Fn12058 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn12058
func Fn12058(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12111 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12111
func Fn12111(*base.Module, int32, int32, int32) int32

//go:linkname Fn12112 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12112
func Fn12112(*base.Module, int32, int32, int32) int32

//go:linkname Fn12114 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12114
func Fn12114(*base.Module, int32, int32, int32) int32

//go:linkname Fn12115 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12115
func Fn12115(*base.Module, int32, int32, int32) int32

//go:linkname Fn12119 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12119
func Fn12119(*base.Module, int32, int32, int32) int32

//go:linkname Fn12124 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12124
func Fn12124(*base.Module, int32, int32) int32

//go:linkname Fn12155 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12155
func Fn12155(*base.Module, int32, int32)

//go:linkname Fn12178 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12178
func Fn12178(*base.Module, int32, int32) int32

//go:linkname Fn12181 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn12181
func Fn12181(*base.Module, int32, int32) int32

//go:linkname Fn12191 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12191
func Fn12191(*base.Module, int32) int32

//go:linkname Fn12206 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn12206
func Fn12206(*base.Module, int64, int32, int32, int32) int32

//go:linkname Fn12216 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12216
func Fn12216(*base.Module, int32, int32, int32)

//go:linkname Fn12217 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12217
func Fn12217(*base.Module, int32, int32, int32) int32

//go:linkname Fn12219 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12219
func Fn12219(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12220 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12220
func Fn12220(*base.Module, int32, int32, int32)

//go:linkname Fn12230 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12230
func Fn12230(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12231 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12231
func Fn12231(*base.Module, int32) int32

//go:linkname Fn12232 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12232
func Fn12232(*base.Module, int32) int32

//go:linkname Fn12233 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12233
func Fn12233(*base.Module, int32, int32) int32

//go:linkname Fn12239 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12239
func Fn12239(*base.Module, int32, int32) int32

//go:linkname Fn12240 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12240
func Fn12240(*base.Module, int32, int32) int32

//go:linkname Fn12256 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12256
func Fn12256(*base.Module, int32, int32) int32

//go:linkname Fn12266 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12266
func Fn12266(*base.Module, int32, int32, int32)

//go:linkname Fn12323 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12323
func Fn12323(*base.Module, int32)

//go:linkname Fn12370 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12370
func Fn12370(*base.Module, int32, int32) int32

//go:linkname Fn12371 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12371
func Fn12371(*base.Module, int32, int32)

//go:linkname Fn12375 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12375
func Fn12375(*base.Module, int32)

//go:linkname Fn12378 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12378
func Fn12378(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12393 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12393
func Fn12393(*base.Module, int32, int32) int32

//go:linkname Fn12419 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12419
func Fn12419(*base.Module, int32, int32)

//go:linkname Fn12427 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn12427
func Fn12427(*base.Module, int32, int32, int32)

//go:linkname Fn12476 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn12476
func Fn12476(*base.Module, int32, int32)

//go:linkname Fn12485 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12485
func Fn12485(*base.Module, int32, int32, int32) int32

//go:linkname Fn12486 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12486
func Fn12486(*base.Module, int32, int32, int32)

//go:linkname Fn12501 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12501
func Fn12501(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12513 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12513
func Fn12513(*base.Module, int32, int32) int32

//go:linkname Fn12532 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12532
func Fn12532(*base.Module, int32)

//go:linkname Fn12537 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12537
func Fn12537(*base.Module, int32)

//go:linkname Fn12558 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12558
func Fn12558(*base.Module, int32, int32)

//go:linkname Fn12567 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12567
func Fn12567(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12592 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12592
func Fn12592(*base.Module, int32, int32, int32) int32

//go:linkname Fn12594 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12594
func Fn12594(*base.Module, int32, int32) int32

//go:linkname Fn12595 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12595
func Fn12595(*base.Module, int32) int32

//go:linkname Fn12604 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12604
func Fn12604(*base.Module, int32, int32) int32

//go:linkname Fn12606 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn12606
func Fn12606(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12623 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12623
func Fn12623(*base.Module, int32, int32)

//go:linkname Fn12624 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12624
func Fn12624(*base.Module, int32)

//go:linkname Fn12660 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12660
func Fn12660(*base.Module, int32, int32)

//go:linkname Fn12672 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12672
func Fn12672(*base.Module, int32)

//go:linkname Fn12697 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12697
func Fn12697(*base.Module, int32)

//go:linkname Fn12710 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12710
func Fn12710(*base.Module, int32) int32

//go:linkname Fn12756 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12756
func Fn12756(*base.Module, int32, int32)

//go:linkname Fn12774 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12774
func Fn12774(*base.Module, int32)

//go:linkname Fn12842 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12842
func Fn12842(*base.Module, int32)

//go:linkname Fn12877 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12877
func Fn12877(*base.Module, int32) int32

//go:linkname Fn12897 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12897
func Fn12897(*base.Module, int32)

//go:linkname Fn12910 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12910
func Fn12910(*base.Module, int64, int32) int64

//go:linkname Fn12934 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12934
func Fn12934(*base.Module, int32)

//go:linkname Fn12969 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12969
func Fn12969(*base.Module, int32)

//go:linkname Fn12993 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12993
func Fn12993(*base.Module, int32)

//go:linkname Fn13002 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13002
func Fn13002(*base.Module, int32)

//go:linkname Fn13036 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13036
func Fn13036(*base.Module, int32, int32, int32)

//go:linkname Fn13084 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13084
func Fn13084(*base.Module, int32)

//go:linkname Fn13085 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13085
func Fn13085(*base.Module, int32)

//go:linkname Fn13086 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13086
func Fn13086(*base.Module, int32, int32)

//go:linkname Fn13221 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13221
func Fn13221(*base.Module, int32)

//go:linkname Fn13264 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13264
func Fn13264(*base.Module, int32)

//go:linkname Fn13265 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13265
func Fn13265(*base.Module, int32)

//go:linkname Fn13269 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13269
func Fn13269(*base.Module, int32)

//go:linkname Fn13272 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13272
func Fn13272(*base.Module, int32) int32

//go:linkname Fn13310 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13310
func Fn13310(*base.Module, int32)

//go:linkname Fn13338 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13338
func Fn13338(*base.Module, int32)

//go:linkname Fn13403 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13403
func Fn13403(*base.Module, int32, int32)

//go:linkname Fn13405 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13405
func Fn13405(*base.Module, int32, int32)

//go:linkname Fn13506 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13506
func Fn13506(*base.Module, int32)

//go:linkname Fn13555 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13555
func Fn13555(*base.Module, int32)

//go:linkname Fn13586 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13586
func Fn13586(*base.Module, int32)

//go:linkname Fn13605 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13605
func Fn13605(*base.Module, int32)

//go:linkname Fn13606 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13606
func Fn13606(*base.Module, int32, int32)

//go:linkname Fn13607 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13607
func Fn13607(*base.Module, int32)

//go:linkname Fn13617 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13617
func Fn13617(*base.Module, int32, int32)

//go:linkname Fn13651 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13651
func Fn13651(*base.Module, int32, int32)

//go:linkname Fn13654 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13654
func Fn13654(*base.Module, int32, int32)

//go:linkname Fn13657 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13657
func Fn13657(*base.Module, int32)

//go:linkname Fn13669 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn13669
func Fn13669(*base.Module, int32)

//go:linkname Fn13670 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13670
func Fn13670(*base.Module, int32)

//go:linkname Fn13671 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn13671
func Fn13671(*base.Module, int32) int32

//go:linkname Fn13686 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13686
func Fn13686(*base.Module, int32, int32)

//go:linkname Fn13719 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn13719
func Fn13719(*base.Module, int32, int32)

//go:linkname Fn13720 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13720
func Fn13720(*base.Module, int32, int32)

//go:linkname Fn13732 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13732
func Fn13732(*base.Module, int32) int32

//go:linkname Fn13736 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13736
func Fn13736(*base.Module, int32, int32) int32

//go:linkname Fn13739 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13739
func Fn13739(*base.Module, int32)

//go:linkname Fn13819 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13819
func Fn13819(*base.Module, int32) int32

//go:linkname Fn13923 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13923
func Fn13923(*base.Module, int32, int32)

//go:linkname Fn13928 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13928
func Fn13928(*base.Module, int32, int32)

//go:linkname Fn13950 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13950
func Fn13950(*base.Module, int32) int32

//go:linkname Fn13960 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13960
func Fn13960(*base.Module, int32) int32

//go:linkname Fn13961 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13961
func Fn13961(*base.Module, int32, int32) int32

//go:linkname Fn13964 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13964
func Fn13964(*base.Module, int32, int32)

//go:linkname Fn13966 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13966
func Fn13966(*base.Module, int32)

//go:linkname Fn14006 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn14006
func Fn14006(*base.Module, int32, int32)

//go:linkname Fn14020 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn14020
func Fn14020(*base.Module) int32

//go:linkname Fn14039 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14039
func Fn14039(*base.Module, int32)

//go:linkname Fn14112 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14112
func Fn14112(*base.Module, int32, int32) int32

//go:linkname Fn14130 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14130
func Fn14130(*base.Module, int32)

//go:linkname Fn14276 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn14276
func Fn14276(*base.Module, int32, float64, float64, int32) int32

//go:linkname Fn14307 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn14307
func Fn14307(*base.Module, int32)

//go:linkname Fn14308 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn14308
func Fn14308(*base.Module, int32, int32)

//go:linkname Fn14539 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14539
func Fn14539(*base.Module, int32) int32

//go:linkname Fn14546 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14546
func Fn14546(*base.Module, int32, int32)

//go:linkname Fn14575 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14575
func Fn14575(*base.Module, int32, float64)

//go:linkname Fn14599 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14599
func Fn14599(*base.Module, int32) int32

//go:linkname Fn14600 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14600
func Fn14600(*base.Module, int32) int32

//go:linkname Fn14643 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14643
func Fn14643(*base.Module, int32)

//go:linkname Fn14803 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn14803
func Fn14803(*base.Module, int32, int64) int64

//go:linkname Fn14813 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn14813
func Fn14813(*base.Module, int32, int32, int32)

//go:linkname Fn14816 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn14816
func Fn14816(*base.Module, int32, int32, int32)

//go:linkname Fn14825 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn14825
func Fn14825(*base.Module, int32, int32)

//go:linkname Fn14857 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14857
func Fn14857(*base.Module, int32)

//go:linkname Fn14983 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14983
func Fn14983(*base.Module, int32)

//go:linkname Fn15044 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15044
func Fn15044(*base.Module, int32, int32)

//go:linkname Fn15086 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15086
func Fn15086(*base.Module, int32)

//go:linkname Fn15176 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15176
func Fn15176(*base.Module, int32)

//go:linkname Fn15177 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15177
func Fn15177(*base.Module, int32, int32, int32)

//go:linkname Fn15200 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn15200
func Fn15200(*base.Module, int32, int32, int32)

//go:linkname Fn15212 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15212
func Fn15212(*base.Module, int32)

//go:linkname Fn15215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15215
func Fn15215(*base.Module, int32)

//go:linkname Fn15216 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15216
func Fn15216(*base.Module, int32)

//go:linkname Fn15221 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15221
func Fn15221(*base.Module, int32, int32)

//go:linkname Fn15225 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15225
func Fn15225(*base.Module, int32)

//go:linkname Fn15228 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15228
func Fn15228(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15229 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn15229
func Fn15229(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15247 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15247
func Fn15247(*base.Module, int32, int32, int32)

//go:linkname Fn15259 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15259
func Fn15259(*base.Module, int32)

//go:linkname Fn15265 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15265
func Fn15265(*base.Module, int32, int32)

//go:linkname Fn15308 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15308
func Fn15308(*base.Module, int32)

//go:linkname Fn15315 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15315
func Fn15315(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15366 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15366
func Fn15366(*base.Module, int32, int32) int32

//go:linkname Fn15392 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15392
func Fn15392(*base.Module, int32, int32) int32

//go:linkname Fn15455 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15455
func Fn15455(*base.Module, int32)

//go:linkname Fn15456 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15456
func Fn15456(*base.Module, int32)

//go:linkname Fn15475 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15475
func Fn15475(*base.Module, int32, int32) int32

//go:linkname Fn15499 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15499
func Fn15499(*base.Module, int32, int32) int32

//go:linkname Fn15505 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15505
func Fn15505(*base.Module, int32, int32) int32

//go:linkname Fn15512 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15512
func Fn15512(*base.Module, int32, int32)

//go:linkname Fn15514 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15514
func Fn15514(*base.Module, int32)

//go:linkname Fn15528 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15528
func Fn15528(*base.Module, int32) int32

//go:linkname Fn15545 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15545
func Fn15545(*base.Module, int32) int32

//go:linkname Fn15559 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15559
func Fn15559(*base.Module, int32) int32

//go:linkname Fn15571 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15571
func Fn15571(*base.Module, int32, int32) int32

//go:linkname Fn15580 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15580
func Fn15580(*base.Module, int32, int32) int32

//go:linkname Fn15604 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15604
func Fn15604(*base.Module, int32, int32, int32)

//go:linkname Fn15606 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15606
func Fn15606(*base.Module, int32, int32)

//go:linkname Fn15612 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15612
func Fn15612(*base.Module, int32, int32, int32)

//go:linkname Fn15629 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15629
func Fn15629(*base.Module, int32, int32) int32

//go:linkname Fn15670 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15670
func Fn15670(*base.Module, int32, int32)

//go:linkname Fn15681 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15681
func Fn15681(*base.Module, int32)

//go:linkname Fn15682 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15682
func Fn15682(*base.Module, int32, int32)

//go:linkname Fn15687 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15687
func Fn15687(*base.Module, int32, int32)

//go:linkname Fn15688 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15688
func Fn15688(*base.Module, int32)

//go:linkname Fn15692 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15692
func Fn15692(*base.Module, int32)

//go:linkname Fn15697 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15697
func Fn15697(*base.Module, int32, int32)

//go:linkname Fn15701 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15701
func Fn15701(*base.Module, int32)

//go:linkname Fn15706 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15706
func Fn15706(*base.Module, int32)

//go:linkname Fn15709 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15709
func Fn15709(*base.Module, int32)

//go:linkname Fn15710 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15710
func Fn15710(*base.Module, int32, int32)

//go:linkname Fn15712 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15712
func Fn15712(*base.Module, int32, int32)

//go:linkname Fn15713 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15713
func Fn15713(*base.Module, int32) int32

//go:linkname Fn15719 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15719
func Fn15719(*base.Module, int32, int32)

//go:linkname Fn15730 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15730
func Fn15730(*base.Module, int32)

//go:linkname Fn15732 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15732
func Fn15732(*base.Module, int32, int32)

//go:linkname Fn15734 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15734
func Fn15734(*base.Module, int32, int32)

//go:linkname Fn15770 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15770
func Fn15770(*base.Module, int32, int32, int32)

//go:linkname Fn15772 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15772
func Fn15772(*base.Module, int32, int32, int32) int32

//go:linkname Fn15773 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15773
func Fn15773(*base.Module, int32, int32, int32)

//go:linkname Fn15776 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15776
func Fn15776(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15779 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15779
func Fn15779(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15781 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15781
func Fn15781(*base.Module, int32, int32, int32)

//go:linkname Fn15783 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15783
func Fn15783(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15784 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn15784
func Fn15784(*base.Module, int32, int32, int32)

//go:linkname Fn15786 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn15786
func Fn15786(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn15798 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15798
func Fn15798(*base.Module, int32) int32

//go:linkname Fn15800 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15800
func Fn15800(*base.Module, int32, int32)

//go:linkname Fn15801 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15801
func Fn15801(*base.Module, int32, int32, int32) int32

//go:linkname Fn15812 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15812
func Fn15812(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15813 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15813
func Fn15813(*base.Module, int32)

//go:linkname Fn15814 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15814
func Fn15814(*base.Module, int32)

//go:linkname Fn15818 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15818
func Fn15818(*base.Module, int32, int32)

//go:linkname Fn15826 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15826
func Fn15826(*base.Module, int32, int32) int32

//go:linkname Fn15843 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15843
func Fn15843(*base.Module, int32)

//go:linkname Fn15884 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15884
func Fn15884(*base.Module, int32)

//go:linkname Fn15902 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15902
func Fn15902(*base.Module, int32, int32, int32)

//go:linkname Fn15946 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15946
func Fn15946(*base.Module, int32)

//go:linkname Fn15973 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15973
func Fn15973(*base.Module, int32, int32, int32) int32

//go:linkname Fn15975 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15975
func Fn15975(*base.Module, int32)

//go:linkname Fn15976 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15976
func Fn15976(*base.Module, int32)

//go:linkname Fn15983 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15983
func Fn15983(*base.Module, int32, int32)

//go:linkname Fn15984 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15984
func Fn15984(*base.Module, int32, int32)

//go:linkname Fn15985 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15985
func Fn15985(*base.Module, int32, int32, int32) int32

//go:linkname Fn15988 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn15988
func Fn15988(*base.Module, int32) int32

//go:linkname Fn15989 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15989
func Fn15989(*base.Module, int32) int32

//go:linkname Fn15990 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15990
func Fn15990(*base.Module, int32)

//go:linkname Fn15996 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15996
func Fn15996(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16021 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16021
func Fn16021(*base.Module, int32, int32, int32)

//go:linkname Fn16023 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16023
func Fn16023(*base.Module, int32) int32

//go:linkname Fn16324 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16324
func Fn16324(*base.Module, int32, int32, int32)

//go:linkname Fn16341 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16341
func Fn16341(*base.Module, int32)

//go:linkname Fn16342 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16342
func Fn16342(*base.Module, int32)

//go:linkname Fn16344 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16344
func Fn16344(*base.Module, int32)

//go:linkname Fn16357 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16357
func Fn16357(*base.Module, int32)

//go:linkname Fn16360 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16360
func Fn16360(*base.Module, int32, int32) int32

//go:linkname Fn16362 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16362
func Fn16362(*base.Module, int32)

//go:linkname Fn16420 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16420
func Fn16420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16452 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16452
func Fn16452(*base.Module, int32, int32)

//go:linkname Fn16454 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16454
func Fn16454(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16464 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16464
func Fn16464(*base.Module, int32) int32

//go:linkname Fn16481 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16481
func Fn16481(*base.Module, int32, int32)

//go:linkname Fn16504 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16504
func Fn16504(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16506 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16506
func Fn16506(*base.Module, int32, int32, int32)

//go:linkname Fn16509 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16509
func Fn16509(*base.Module, int32, int32)

//go:linkname Fn16517 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16517
func Fn16517(*base.Module, int32) int32

//go:linkname Fn16519 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16519
func Fn16519(*base.Module, int32) int32

//go:linkname Fn16526 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16526
func Fn16526(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16555 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16555
func Fn16555(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16563 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16563
func Fn16563(*base.Module, int32) int32

//go:linkname Fn16585 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16585
func Fn16585(*base.Module, int32)

//go:linkname Fn16597 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16597
func Fn16597(*base.Module, int32) int32

//go:linkname Fn16607 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16607
func Fn16607(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16630 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16630
func Fn16630(*base.Module, int32, int32)

//go:linkname Fn16635 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16635
func Fn16635(*base.Module, int32)

//go:linkname Fn16640 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16640
func Fn16640(*base.Module, int32)

//go:linkname Fn16669 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16669
func Fn16669(*base.Module, int32) int32

//go:linkname Fn16730 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16730
func Fn16730(*base.Module, int32)

//go:linkname Fn16740 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16740
func Fn16740(*base.Module, int32) int32

//go:linkname Fn16762 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16762
func Fn16762(*base.Module, int32)

//go:linkname Fn16782 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16782
func Fn16782(*base.Module, int32)

//go:linkname Fn16870 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16870
func Fn16870(*base.Module, int32)

//go:linkname Fn16884 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16884
func Fn16884(*base.Module, int32) int32

//go:linkname Fn16909 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16909
func Fn16909(*base.Module, int32) int32

//go:linkname Fn16911 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16911
func Fn16911(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16950 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16950
func Fn16950(*base.Module, int32, int32)

//go:linkname Fn16955 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16955
func Fn16955(*base.Module, int32, int32)

//go:linkname Fn16960 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16960
func Fn16960(*base.Module, int32) int32

//go:linkname Fn16993 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16993
func Fn16993(*base.Module, int32) int32

//go:linkname Fn16996 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16996
func Fn16996(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17008 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn17008
func Fn17008(*base.Module, int32, int32)

//go:linkname Fn17010 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17010
func Fn17010(*base.Module, int32)

//go:linkname Fn17011 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17011
func Fn17011(*base.Module, int32)

//go:linkname Fn17012 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17012
func Fn17012(*base.Module, int32) int32

//go:linkname Fn17028 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17028
func Fn17028(*base.Module, int32) int32

//go:linkname Fn17115 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17115
func Fn17115(*base.Module, int32) int32

//go:linkname Fn17124 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn17124
func Fn17124(*base.Module, int32, int32)

//go:linkname Fn17238 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17238
func Fn17238(*base.Module, int32) int32

//go:linkname Fn17276 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17276
func Fn17276(*base.Module, int32) int32

//go:linkname Fn17277 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17277
func Fn17277(*base.Module, int32)

//go:linkname Fn17289 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17289
func Fn17289(*base.Module, int32)

//go:linkname Fn17290 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17290
func Fn17290(*base.Module, int32)

//go:linkname Fn17303 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17303
func Fn17303(*base.Module, int32)

//go:linkname Fn17305 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17305
func Fn17305(*base.Module, int32)

//go:linkname Fn17327 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17327
func Fn17327(*base.Module, int32)

//go:linkname Fn17328 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17328
func Fn17328(*base.Module, int32)

//go:linkname Fn17344 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17344
func Fn17344(*base.Module, int32) int32

//go:linkname Fn17353 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17353
func Fn17353(*base.Module, int32, int32)

//go:linkname Fn17402 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17402
func Fn17402(*base.Module, int32) int32

//go:linkname Fn17431 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17431
func Fn17431(*base.Module, int32) int32

//go:linkname Fn17444 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17444
func Fn17444(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17514 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17514
func Fn17514(*base.Module, int32, int32)

//go:linkname Fn17515 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17515
func Fn17515(*base.Module, int32)

//go:linkname Fn17516 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17516
func Fn17516(*base.Module, int32)

//go:linkname Fn17520 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17520
func Fn17520(*base.Module, int32) int32

//go:linkname Fn17549 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17549
func Fn17549(*base.Module, int32) int32

//go:linkname Fn17600 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17600
func Fn17600(*base.Module, int32) int32

//go:linkname Fn17611 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17611
func Fn17611(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17644 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17644
func Fn17644(*base.Module, int32, int32)

//go:linkname Fn17673 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17673
func Fn17673(*base.Module, int32) int32

//go:linkname Fn17674 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17674
func Fn17674(*base.Module, int32)

//go:linkname Fn17675 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17675
func Fn17675(*base.Module, int32)

//go:linkname Fn17691 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17691
func Fn17691(*base.Module, int32) int32

//go:linkname Fn17697 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17697
func Fn17697(*base.Module, int32, int32)

//go:linkname Fn17723 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17723
func Fn17723(*base.Module, int32) int32

//go:linkname Fn17724 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17724
func Fn17724(*base.Module, int32)

//go:linkname Fn17725 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17725
func Fn17725(*base.Module, int32)

//go:linkname Fn17726 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17726
func Fn17726(*base.Module, int32)

//go:linkname Fn17745 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17745
func Fn17745(*base.Module, int32)

//go:linkname Fn17746 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17746
func Fn17746(*base.Module, int32)

//go:linkname Fn17748 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17748
func Fn17748(*base.Module, int32) int32

//go:linkname Fn17761 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17761
func Fn17761(*base.Module, int32) int32

//go:linkname Fn17775 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17775
func Fn17775(*base.Module, int32)

//go:linkname Fn17776 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17776
func Fn17776(*base.Module, int32)

//go:linkname Fn17787 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17787
func Fn17787(*base.Module, int32) int32

//go:linkname Fn17788 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17788
func Fn17788(*base.Module, int32)

//go:linkname Fn17800 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17800
func Fn17800(*base.Module, int32) int32

//go:linkname Fn17802 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn17802
func Fn17802(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17875 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17875
func Fn17875(*base.Module, int32)

//go:linkname Fn17876 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17876
func Fn17876(*base.Module, int32)

//go:linkname Fn17880 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17880
func Fn17880(*base.Module, int32) int32

//go:linkname Fn18061 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18061
func Fn18061(*base.Module, int32) int32

//go:linkname Fn18062 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18062
func Fn18062(*base.Module, int32)

//go:linkname Fn18087 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18087
func Fn18087(*base.Module, int32)

//go:linkname Fn18093 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18093
func Fn18093(*base.Module, int32)

//go:linkname Fn18121 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18121
func Fn18121(*base.Module, int32) int32

//go:linkname Fn18132 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18132
func Fn18132(*base.Module, int32)

//go:linkname Fn18133 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18133
func Fn18133(*base.Module, int32)

//go:linkname Fn18134 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18134
func Fn18134(*base.Module, int32)

//go:linkname Fn18135 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18135
func Fn18135(*base.Module, int32)

//go:linkname Fn18173 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18173
func Fn18173(*base.Module, int32) int32

//go:linkname Fn18174 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18174
func Fn18174(*base.Module, int32)

//go:linkname Fn18188 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18188
func Fn18188(*base.Module, int32) int32

//go:linkname Fn18203 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18203
func Fn18203(*base.Module, int32)

//go:linkname Fn18213 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18213
func Fn18213(*base.Module, int32) int32

//go:linkname Fn18214 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18214
func Fn18214(*base.Module, int32)

//go:linkname Fn18234 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn18234
func Fn18234(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18254 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn18254
func Fn18254(*base.Module, int32, int32)

//go:linkname Fn18255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18255
func Fn18255(*base.Module, int32)

//go:linkname Fn18256 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18256
func Fn18256(*base.Module, int32)

//go:linkname Fn18259 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18259
func Fn18259(*base.Module, int32) int32

//go:linkname Fn18317 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn18317
func Fn18317(*base.Module, int32, int32, int32)

//go:linkname Fn18318 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18318
func Fn18318(*base.Module, int32) int32

//go:linkname Fn18326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18326
func Fn18326(*base.Module, int32, int32)

//go:linkname Fn18413 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18413
func Fn18413(*base.Module, int32) int32

//go:linkname Fn18414 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18414
func Fn18414(*base.Module, int32, int32, int32) int32

//go:linkname Fn18486 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18486
func Fn18486(*base.Module, int32) int32

//go:linkname Fn18600 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18600
func Fn18600(*base.Module, int32) int32

//go:linkname Fn18624 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18624
func Fn18624(*base.Module, int32) int32

//go:linkname Fn18679 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18679
func Fn18679(*base.Module, int32) int32

//go:linkname Fn18710 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18710
func Fn18710(*base.Module, int32) int32

//go:linkname Fn18747 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18747
func Fn18747(*base.Module, int32) int32

//go:linkname Fn18772 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18772
func Fn18772(*base.Module, int32) int32

//go:linkname Fn18799 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18799
func Fn18799(*base.Module, int32) int32

//go:linkname Fn18810 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18810
func Fn18810(*base.Module, int32) int32

//go:linkname Fn18811 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18811
func Fn18811(*base.Module, int32)

//go:linkname Fn18823 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18823
func Fn18823(*base.Module, int32) int32

//go:linkname Fn18824 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18824
func Fn18824(*base.Module, int32)

//go:linkname Fn18896 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18896
func Fn18896(*base.Module, int32) int32

//go:linkname Fn18937 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18937
func Fn18937(*base.Module, int32) int32

//go:linkname Fn18948 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18948
func Fn18948(*base.Module, int32) int32

//go:linkname Fn18949 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18949
func Fn18949(*base.Module, int32)

//go:linkname Fn18950 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18950
func Fn18950(*base.Module, int32)

//go:linkname Fn18985 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18985
func Fn18985(*base.Module, int32) int32

//go:linkname Fn18986 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18986
func Fn18986(*base.Module, int32)

//go:linkname Fn19012 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19012
func Fn19012(*base.Module, int32) int32

//go:linkname Fn19066 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19066
func Fn19066(*base.Module, int32)

//go:linkname Fn19104 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19104
func Fn19104(*base.Module, int32) int32

//go:linkname Fn19178 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19178
func Fn19178(*base.Module, int32) int32

//go:linkname Fn19179 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19179
func Fn19179(*base.Module, int32)

//go:linkname Fn19214 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19214
func Fn19214(*base.Module, int32) int32

//go:linkname Fn19244 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19244
func Fn19244(*base.Module, int32) int32

//go:linkname Fn19432 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19432
func Fn19432(*base.Module, int32)

//go:linkname Fn19443 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19443
func Fn19443(*base.Module, int32) int32

//go:linkname Fn20054 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20054
func Fn20054(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn20078 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20078
func Fn20078(*base.Module, int32)

//go:linkname Fn20106 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20106
func Fn20106(*base.Module, int32)

//go:linkname Fn20109 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20109
func Fn20109(*base.Module, int32)

//go:linkname Fn20113 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20113
func Fn20113(*base.Module, int32)

//go:linkname Fn20118 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20118
func Fn20118(*base.Module, int32)

//go:linkname Fn20122 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20122
func Fn20122(*base.Module, int32) int32

//go:linkname Fn20153 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20153
func Fn20153(*base.Module, int32, int32)

//go:linkname Fn20155 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20155
func Fn20155(*base.Module, int32, int32)

//go:linkname Fn20157 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20157
func Fn20157(*base.Module, int32, int32)

//go:linkname Fn20190 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20190
func Fn20190(*base.Module, int32)

//go:linkname Fn20191 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20191
func Fn20191(*base.Module, int32)

//go:linkname Fn20197 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20197
func Fn20197(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20199 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20199
func Fn20199(*base.Module, int32)

//go:linkname Fn20200 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20200
func Fn20200(*base.Module, int32)

//go:linkname Fn20201 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20201
func Fn20201(*base.Module, int32)

//go:linkname Fn20212 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20212
func Fn20212(*base.Module, int32)

//go:linkname Fn20215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20215
func Fn20215(*base.Module, int32) int32

//go:linkname Fn20216 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20216
func Fn20216(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20241 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20241
func Fn20241(*base.Module, int32)

//go:linkname Fn20254 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20254
func Fn20254(*base.Module, int32)

//go:linkname Fn20258 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20258
func Fn20258(*base.Module, int32)

//go:linkname Fn20261 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20261
func Fn20261(*base.Module, int32)

//go:linkname Fn20267 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20267
func Fn20267(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20279 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20279
func Fn20279(*base.Module, int32)

//go:linkname Fn20283 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20283
func Fn20283(*base.Module, int32)

//go:linkname Fn20298 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20298
func Fn20298(*base.Module, int32)

//go:linkname Fn20299 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20299
func Fn20299(*base.Module, int32)

//go:linkname Fn20308 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20308
func Fn20308(*base.Module, int32)

//go:linkname Fn20318 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20318
func Fn20318(*base.Module, int32)

//go:linkname Fn20339 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20339
func Fn20339(*base.Module, int32)

//go:linkname Fn20357 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20357
func Fn20357(*base.Module, int32)

//go:linkname Fn20369 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20369
func Fn20369(*base.Module, int32, int32, int32)

//go:linkname Fn20376 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20376
func Fn20376(*base.Module, int32, int32, int32)

//go:linkname Fn20382 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20382
func Fn20382(*base.Module, int32, int32, int32)

//go:linkname Fn20384 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20384
func Fn20384(*base.Module, int32, int32, int32)

//go:linkname Fn20413 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20413
func Fn20413(*base.Module, int32, int32, int32)

//go:linkname Fn20421 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn20421
func Fn20421(*base.Module, int32, int32, int32)

//go:linkname Fn20424 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20424
func Fn20424(*base.Module, int32, int32, int32)

//go:linkname Fn20426 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20426
func Fn20426(*base.Module, int32, int32, int32)

//go:linkname Fn20428 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20428
func Fn20428(*base.Module, int32, int32, int32)

//go:linkname Fn20431 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20431
func Fn20431(*base.Module, int32, int32, int32)

//go:linkname Fn20441 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn20441
func Fn20441(*base.Module, int32, int32, int32)

//go:linkname Fn20451 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20451
func Fn20451(*base.Module, int32, int32, int32)

//go:linkname Fn20453 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20453
func Fn20453(*base.Module, int32, int32, int32)

//go:linkname Fn20455 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20455
func Fn20455(*base.Module, int32, int32, int32)

//go:linkname Fn20460 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20460
func Fn20460(*base.Module, int32, int32, int32)

//go:linkname Fn20462 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20462
func Fn20462(*base.Module, int32, int32, int32)

//go:linkname Fn20464 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn20464
func Fn20464(*base.Module, int32, int32, int32)

//go:linkname Fn20482 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20482
func Fn20482(*base.Module, int32, int32, int32)

//go:linkname Fn20484 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20484
func Fn20484(*base.Module, int32, int32, int32)

//go:linkname Fn20548 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20548
func Fn20548(*base.Module, int32, int32, int32)

//go:linkname Fn20839 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20839
func Fn20839(*base.Module, int32, int32)

//go:linkname Fn20847 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20847
func Fn20847(*base.Module, int32, int32, int32)

//go:linkname Fn20851 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20851
func Fn20851(*base.Module, int32, int32)

//go:linkname Fn20856 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20856
func Fn20856(*base.Module, int32, int32)

//go:linkname Fn20867 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20867
func Fn20867(*base.Module, int32, int32)

//go:linkname Fn20994 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20994
func Fn20994(*base.Module, int32)

//go:linkname Fn20998 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn20998
func Fn20998(*base.Module, int32)

//go:linkname Fn21006 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn21006
func Fn21006(*base.Module, int32)

//go:linkname Fn21010 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21010
func Fn21010(*base.Module, int32) int32

//go:linkname Fn21013 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21013
func Fn21013(*base.Module, int32) int32

//go:linkname Fn21023 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21023
func Fn21023(*base.Module, int32) int32

//go:linkname Fn21026 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21026
func Fn21026(*base.Module, int32) int32

//go:linkname Fn21035 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21035
func Fn21035(*base.Module, int32) int32

//go:linkname Fn21038 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21038
func Fn21038(*base.Module, int32) int32

//go:linkname Fn21045 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21045
func Fn21045(*base.Module, int32)

//go:linkname Fn21046 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21046
func Fn21046(*base.Module, int32) int32

//go:linkname Fn21051 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21051
func Fn21051(*base.Module, int32, int32)

//go:linkname Fn21052 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21052
func Fn21052(*base.Module, int32) int32

//go:linkname Fn21057 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21057
func Fn21057(*base.Module, int32)

//go:linkname Fn21058 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21058
func Fn21058(*base.Module, int32) int32

//go:linkname Fn21059 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21059
func Fn21059(*base.Module, int32) int32

//go:linkname Fn21062 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21062
func Fn21062(*base.Module, int32) int32

//go:linkname Fn21065 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21065
func Fn21065(*base.Module, int32) int32

//go:linkname Fn21068 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21068
func Fn21068(*base.Module, int32) int32

//go:linkname Fn21086 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21086
func Fn21086(*base.Module, int32) int32

//go:linkname Fn21121 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn21121
func Fn21121(*base.Module, int32)

//go:linkname Fn21124 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21124
func Fn21124(*base.Module, int32) int32

//go:linkname Fn21132 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21132
func Fn21132(*base.Module, int32) int32

//go:linkname Fn21140 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21140
func Fn21140(*base.Module, int32) int32

//go:linkname Fn21148 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21148
func Fn21148(*base.Module, int32) int32

//go:linkname Fn21159 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21159
func Fn21159(*base.Module, int32)

//go:linkname Fn21172 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21172
func Fn21172(*base.Module, int32)

//go:linkname Fn21176 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21176
func Fn21176(*base.Module, int32) int32

//go:linkname Fn21189 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21189
func Fn21189(*base.Module, int32) int32

//go:linkname Fn21208 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21208
func Fn21208(*base.Module, int32)

//go:linkname Fn21214 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21214
func Fn21214(*base.Module, int32)

//go:linkname Fn21215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21215
func Fn21215(*base.Module, int32) int32

//go:linkname Fn21216 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21216
func Fn21216(*base.Module, int32) int32

//go:linkname Fn21230 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21230
func Fn21230(*base.Module, int32) int32

//go:linkname Fn21233 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21233
func Fn21233(*base.Module, int32) int32

//go:linkname Fn21234 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21234
func Fn21234(*base.Module, int32) int32

//go:linkname Fn21237 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21237
func Fn21237(*base.Module, int32) int32

//go:linkname Fn21240 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21240
func Fn21240(*base.Module, int32) int32

//go:linkname Fn21243 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21243
func Fn21243(*base.Module, int32)

//go:linkname Fn21248 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21248
func Fn21248(*base.Module, int32) int32

//go:linkname Fn21266 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21266
func Fn21266(*base.Module, int32) int32

//go:linkname Fn21272 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn21272
func Fn21272(*base.Module, int32)

//go:linkname Fn21276 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21276
func Fn21276(*base.Module, int32) int32

//go:linkname Fn21282 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21282
func Fn21282(*base.Module, int32) int32

//go:linkname Fn21301 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21301
func Fn21301(*base.Module, int32) int32

//go:linkname Fn21304 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21304
func Fn21304(*base.Module, int32) int32

//go:linkname Fn21308 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn21308
func Fn21308(*base.Module, int32)

//go:linkname Fn21312 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21312
func Fn21312(*base.Module, int32) int32

//go:linkname Fn21324 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21324
func Fn21324(*base.Module, int32)

//go:linkname Fn21325 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21325
func Fn21325(*base.Module, int32) int32

//go:linkname Fn21326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21326
func Fn21326(*base.Module, int32) int32

//go:linkname Fn21330 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21330
func Fn21330(*base.Module, int32) int32

//go:linkname Fn21337 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21337
func Fn21337(*base.Module, int32)

//go:linkname Fn21341 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21341
func Fn21341(*base.Module, int32) int32

//go:linkname Fn21348 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21348
func Fn21348(*base.Module, int32) int32

//go:linkname Fn21359 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21359
func Fn21359(*base.Module, int32)

//go:linkname Fn21363 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21363
func Fn21363(*base.Module, int32) int32

//go:linkname Fn21379 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21379
func Fn21379(*base.Module, int32) int32

//go:linkname Fn21409 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21409
func Fn21409(*base.Module, int32) int32

//go:linkname Fn21421 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21421
func Fn21421(*base.Module, int32) int32

//go:linkname Fn21424 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21424
func Fn21424(*base.Module, int32) int32

//go:linkname Fn21440 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21440
func Fn21440(*base.Module, int32) int32

//go:linkname Fn21444 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21444
func Fn21444(*base.Module, int32) int32

//go:linkname Fn21445 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21445
func Fn21445(*base.Module, int32) int32

//go:linkname Fn21451 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21451
func Fn21451(*base.Module, int32) int32

//go:linkname Fn21475 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21475
func Fn21475(*base.Module, int32)

//go:linkname Fn21481 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21481
func Fn21481(*base.Module, int32) int32

//go:linkname Fn21487 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn21487
func Fn21487(*base.Module, int32)

//go:linkname Fn21507 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn21507
func Fn21507(*base.Module, int32)

//go:linkname Fn21512 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21512
func Fn21512(*base.Module, int32)

//go:linkname Fn21516 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21516
func Fn21516(*base.Module, int32) int32

//go:linkname Fn21610 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21610
func Fn21610(*base.Module, int32) int32

//go:linkname Fn21664 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21664
func Fn21664(*base.Module, int32)

//go:linkname Fn21699 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21699
func Fn21699(*base.Module, int32) int32

//go:linkname Fn21715 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21715
func Fn21715(*base.Module, int32)

//go:linkname Fn21716 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21716
func Fn21716(*base.Module, int32) int32

//go:linkname Fn21717 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21717
func Fn21717(*base.Module, int32) int32

//go:linkname Fn21735 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21735
func Fn21735(*base.Module, int32)

//go:linkname Fn21737 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21737
func Fn21737(*base.Module, int32) int32

//go:linkname Fn21742 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21742
func Fn21742(*base.Module, int32)

//go:linkname Fn21744 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21744
func Fn21744(*base.Module, int32) int32

//go:linkname Fn21747 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21747
func Fn21747(*base.Module, int32) int32

//go:linkname Fn21758 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21758
func Fn21758(*base.Module, int32)

//go:linkname Fn21767 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21767
func Fn21767(*base.Module, int32) int32

//go:linkname Fn21783 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21783
func Fn21783(*base.Module, int32) int32

//go:linkname Fn21804 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21804
func Fn21804(*base.Module, int32) int32

//go:linkname Fn22039 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22039
func Fn22039(*base.Module, int32, int32)

//go:linkname Fn22571 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22571
func Fn22571(*base.Module, int32)

//go:linkname Fn22579 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn22579
func Fn22579(*base.Module, int32, int32)

//go:linkname Fn22599 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22599
func Fn22599(*base.Module, int32)

//go:linkname Fn22614 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22614
func Fn22614(*base.Module, int32, int32)

//go:linkname Fn22639 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn22639
func Fn22639(*base.Module, int32, int32, int32) int32

//go:linkname Fn22649 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22649
func Fn22649(*base.Module, int32)

//go:linkname Fn22679 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22679
func Fn22679(*base.Module, int32, int32)

//go:linkname Fn22691 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22691
func Fn22691(*base.Module, int32)

//go:linkname Fn22694 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22694
func Fn22694(*base.Module, int32)

//go:linkname Fn22809 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22809
func Fn22809(*base.Module, int32, int32) int32

//go:linkname Fn22832 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn22832
func Fn22832(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22838 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn22838
func Fn22838(*base.Module, int32)

//go:linkname Fn22883 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22883
func Fn22883(*base.Module, int32, int32, int32)

//go:linkname Fn22941 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22941
func Fn22941(*base.Module, int32)

//go:linkname Fn22976 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22976
func Fn22976(*base.Module, int32, int32) int32

//go:linkname Fn23157 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn23157
func Fn23157(*base.Module, int32)

//go:linkname Fn23159 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23159
func Fn23159(*base.Module, int32)

//go:linkname Fn23163 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23163
func Fn23163(*base.Module, int32)

//go:linkname Fn23232 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23232
func Fn23232(*base.Module, int32, int32, int32) int32

//go:linkname Fn23256 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23256
func Fn23256(*base.Module, int32)

//go:linkname Fn23364 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23364
func Fn23364(*base.Module, int32, int32) int32

//go:linkname Fn23386 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn23386
func Fn23386(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23469 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23469
func Fn23469(*base.Module, int32, int32, int32)

//go:linkname Fn23478 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23478
func Fn23478(*base.Module, int32, int32, int32)

//go:linkname Fn23479 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23479
func Fn23479(*base.Module, int32, int32) int32

//go:linkname Fn23884 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23884
func Fn23884(*base.Module, int32, int32) int32

//go:linkname Fn23948 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23948
func Fn23948(*base.Module, int32, int32)

//go:linkname Fn24001 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24001
func Fn24001(*base.Module, int32)

//go:linkname Fn24022 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24022
func Fn24022(*base.Module, int32)

//go:linkname Fn24091 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24091
func Fn24091(*base.Module, int32)

//go:linkname Fn24095 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn24095
func Fn24095(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24114 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn24114
func Fn24114(*base.Module, int32, int32, int32)

//go:linkname Fn24150 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24150
func Fn24150(*base.Module, int32, int32)

//go:linkname Fn24152 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn24152
func Fn24152(*base.Module, int32, int32)

//go:linkname Fn24154 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24154
func Fn24154(*base.Module, int32, int32)

//go:linkname Fn24162 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24162
func Fn24162(*base.Module, int32, int32, int32)

//go:linkname Fn24179 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn24179
func Fn24179(*base.Module, int32, int32, int32)

//go:linkname Fn24182 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24182
func Fn24182(*base.Module, int32, int32, int32)

//go:linkname Fn24268 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24268
func Fn24268(*base.Module, int32, int32) int32

//go:linkname Fn24276 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24276
func Fn24276(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24359 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn24359
func Fn24359(*base.Module, int32, int32, int32)

//go:linkname Fn24456 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24456
func Fn24456(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24746 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24746
func Fn24746(*base.Module, int32, int32)

//go:linkname Fn24748 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24748
func Fn24748(*base.Module, int32, int32)

//go:linkname Fn24775 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24775
func Fn24775(*base.Module, int32, int32)

//go:linkname Fn24776 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24776
func Fn24776(*base.Module, int32, int32, int32)

//go:linkname Fn24777 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24777
func Fn24777(*base.Module, int32, int32, int32)

//go:linkname Fn24825 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn24825
func Fn24825(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24829 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn24829
func Fn24829(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24863 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24863
func Fn24863(*base.Module, int32) int32

//go:linkname Fn24907 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24907
func Fn24907(*base.Module, int32, int32)

//go:linkname Fn24996 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24996
func Fn24996(*base.Module, int32, int32) int32

//go:linkname Fn25035 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25035
func Fn25035(*base.Module, int32)

//go:linkname Fn25037 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25037
func Fn25037(*base.Module, int32)

//go:linkname Fn25040 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25040
func Fn25040(*base.Module, int32)

//go:linkname Fn25083 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25083
func Fn25083(*base.Module, int32, int32)

//go:linkname Fn25089 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25089
func Fn25089(*base.Module, int32, int64) int32

//go:linkname Fn25158 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25158
func Fn25158(*base.Module, int32, int32) int32

//go:linkname Fn25165 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25165
func Fn25165(*base.Module, int32, int32)

//go:linkname Fn25174 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25174
func Fn25174(*base.Module, int32)

//go:linkname Fn25292 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn25292
func Fn25292(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25297 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn25297
func Fn25297(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25382 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25382
func Fn25382(*base.Module, int32, int32) int32

//go:linkname Fn25385 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn25385
func Fn25385(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25433 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn25433
func Fn25433(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25579 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn25579
func Fn25579(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25652 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25652
func Fn25652(*base.Module, int32) int32

//go:linkname Fn25665 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25665
func Fn25665(*base.Module, int32)

//go:linkname Fn25678 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25678
func Fn25678(*base.Module, int32) int32

//go:linkname Fn25685 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25685
func Fn25685(*base.Module, int32) int32

//go:linkname Fn25687 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25687
func Fn25687(*base.Module, int32) int32

//go:linkname Fn25718 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25718
func Fn25718(*base.Module, int32, int32) int32

//go:linkname Fn25727 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25727
func Fn25727(*base.Module, int32) int32

//go:linkname Fn25759 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn25759
func Fn25759(*base.Module, int32, int32, int32) int32

//go:linkname Fn25900 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25900
func Fn25900(*base.Module, int32) int32

//go:linkname Fn25910 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25910
func Fn25910(*base.Module, int32) int32

//go:linkname Fn25943 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25943
func Fn25943(*base.Module, int32) int32

//go:linkname Fn25954 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25954
func Fn25954(*base.Module, int32) int32

//go:linkname Fn26009 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26009
func Fn26009(*base.Module, int32) int32

//go:linkname Fn26060 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26060
func Fn26060(*base.Module, int32)

//go:linkname Fn26074 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26074
func Fn26074(*base.Module, int32) int32

//go:linkname Fn26094 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26094
func Fn26094(*base.Module, int32, int32) int32

//go:linkname Fn26212 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26212
func Fn26212(*base.Module, int32, int32)

//go:linkname Fn26234 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26234
func Fn26234(*base.Module, int32, int32) int32

//go:linkname Fn26241 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26241
func Fn26241(*base.Module, int32)

//go:linkname Fn26248 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26248
func Fn26248(*base.Module, int32)

//go:linkname Fn26251 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26251
func Fn26251(*base.Module, int32, int32)

//go:linkname Fn26253 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26253
func Fn26253(*base.Module, int32, int32)

//go:linkname Fn26255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26255
func Fn26255(*base.Module, int32, int32, int32) int32

//go:linkname Fn26270 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn26270
func Fn26270(*base.Module, int32, int32)

//go:linkname Fn26288 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26288
func Fn26288(*base.Module, int32)

//go:linkname Fn26289 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26289
func Fn26289(*base.Module, int32)

//go:linkname Fn26290 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26290
func Fn26290(*base.Module, int32)

//go:linkname Fn26293 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26293
func Fn26293(*base.Module, int32, int32, int32) int32

//go:linkname Fn26294 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26294
func Fn26294(*base.Module, int32, int32, int32)

//go:linkname Fn26295 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26295
func Fn26295(*base.Module, int32, int32)

//go:linkname Fn26300 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26300
func Fn26300(*base.Module, int32, int32)

//go:linkname Fn26301 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26301
func Fn26301(*base.Module, int32, int32, int32)

//go:linkname Fn26304 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26304
func Fn26304(*base.Module, int32)

//go:linkname Fn26339 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26339
func Fn26339(*base.Module, int32, int32, int32)

//go:linkname Fn26340 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26340
func Fn26340(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26363 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn26363
func Fn26363(*base.Module, float64, int32, int32) int32

//go:linkname Fn26447 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26447
func Fn26447(*base.Module, int32, int64, int32, int32, int32, int32) int32

//go:linkname Fn26452 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26452
func Fn26452(*base.Module, int32, int64, int32, int32, int32, int32) int32

//go:linkname Fn26478 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26478
func Fn26478(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn26479 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26479
func Fn26479(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn26514 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26514
func Fn26514(*base.Module, int32, int32, int64, int32, int32)

//go:linkname Fn26547 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26547
func Fn26547(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26568 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26568
func Fn26568(*base.Module, int32)

//go:linkname Fn26576 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26576
func Fn26576(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26578 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn26578
func Fn26578(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn26611 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26611
func Fn26611(*base.Module, int32) int64

//go:linkname Fn26612 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26612
func Fn26612(*base.Module, int32, int32) int32

//go:linkname Fn26613 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26613
func Fn26613(*base.Module, int32, int32) int32

//go:linkname Fn26614 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26614
func Fn26614(*base.Module, int64, int32) int32

//go:linkname Fn26615 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26615
func Fn26615(*base.Module, int32, int32) int32

//go:linkname Fn26616 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26616
func Fn26616(*base.Module, int64, int32) int32

//go:linkname Fn26619 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn26619
func Fn26619(*base.Module, float64, int32) int32

//go:linkname Fn26622 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26622
func Fn26622(*base.Module, int32, int32, int32)

//go:linkname Fn26623 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26623
func Fn26623(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26624 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26624
func Fn26624(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn26627 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26627
func Fn26627(*base.Module, int32, int32)

//go:linkname Fn26628 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26628
func Fn26628(*base.Module, int32, int32, int32)

//go:linkname Fn26641 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26641
func Fn26641(*base.Module, int32, int32, int32)

//go:linkname Fn26651 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26651
func Fn26651(*base.Module, int32, int32, int32)

//go:linkname Fn26652 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26652
func Fn26652(*base.Module, int32, int32)

//go:linkname Fn26665 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26665
func Fn26665(*base.Module, int32)

//go:linkname Fn26667 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26667
func Fn26667(*base.Module, int32, int32) int32

//go:linkname Fn26668 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26668
func Fn26668(*base.Module, int32, int32) int32

//go:linkname Fn26678 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn26678
func Fn26678(*base.Module, int32, int32)

//go:linkname Fn26682 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26682
func Fn26682(*base.Module, int32) int32

//go:linkname Fn26745 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26745
func Fn26745(*base.Module, int32) int32

//go:linkname Fn26757 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26757
func Fn26757(*base.Module, int32)

//go:linkname Fn26762 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26762
func Fn26762(*base.Module, int32) int32

//go:linkname Fn26835 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26835
func Fn26835(*base.Module, int32)

//go:linkname Fn26836 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn26836
func Fn26836(*base.Module, int32, int32)

//go:linkname Fn26837 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26837
func Fn26837(*base.Module, int32)

//go:linkname Fn26839 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn26839
func Fn26839(*base.Module, int32, int32)

//go:linkname Fn26908 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26908
func Fn26908(*base.Module) int64

//go:linkname Fn26912 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26912
func Fn26912(*base.Module, int32, int32) int32

//go:linkname Fn26924 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26924
func Fn26924(*base.Module, int32, int32) int64

//go:linkname Fn26955 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26955
func Fn26955(*base.Module, int32, int32)

//go:linkname Fn26994 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26994
func Fn26994(*base.Module) int32

//go:linkname Fn27116 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27116
func Fn27116(*base.Module, int32, int32) int32

//go:linkname Fn27135 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27135
func Fn27135(*base.Module, int32, int32) int32

//go:linkname Fn27232 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn27232
func Fn27232(*base.Module, int32, int32)

//go:linkname Fn27253 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27253
func Fn27253(*base.Module, int32, int32, int32) int32

//go:linkname Fn27258 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn27258
func Fn27258(*base.Module, int32, int32, int32) int32

//go:linkname Fn27440 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27440
func Fn27440(*base.Module, int32, int32) int32

//go:linkname Fn27488 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27488
func Fn27488(*base.Module, int32, int32) int32

//go:linkname Fn27815 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27815
func Fn27815(*base.Module, int32, int32) int32

//go:linkname Fn27910 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn27910
func Fn27910(*base.Module, int32, int32) int32

//go:linkname Fn27918 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27918
func Fn27918(*base.Module, int32, int32) int32

//go:linkname Fn27920 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27920
func Fn27920(*base.Module, int32, int32) int32

//go:linkname Fn28240 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28240
func Fn28240(*base.Module, int32)

//go:linkname Fn28251 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28251
func Fn28251(*base.Module, int32, int32, int32)

//go:linkname Fn28461 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28461
func Fn28461(*base.Module, int32, int32, int32)

//go:linkname Fn28478 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28478
func Fn28478(*base.Module, int32) int32

//go:linkname Fn28510 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28510
func Fn28510(*base.Module, int32)

//go:linkname Fn28521 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn28521
func Fn28521(*base.Module, int32)

//go:linkname Fn28540 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28540
func Fn28540(*base.Module, int32, int32)

//go:linkname Fn28552 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28552
func Fn28552(*base.Module, int32, int32) int32

//go:linkname Fn28568 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28568
func Fn28568(*base.Module, int32, int32)

//go:linkname Fn28569 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28569
func Fn28569(*base.Module, int32)

//go:linkname Fn28576 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28576
func Fn28576(*base.Module, int32) int32

//go:linkname Fn28655 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28655
func Fn28655(*base.Module, int32, int32)

//go:linkname Fn28724 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28724
func Fn28724(*base.Module, int32) int32

//go:linkname Fn28758 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28758
func Fn28758(*base.Module, int32, int32)

//go:linkname Fn28759 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28759
func Fn28759(*base.Module, int32)

//go:linkname Fn28774 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28774
func Fn28774(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn28793 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28793
func Fn28793(*base.Module, int32)

//go:linkname Fn28794 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28794
func Fn28794(*base.Module, int32, int32)

//go:linkname Fn28816 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28816
func Fn28816(*base.Module, int32, int32, int32, int32)

//go:linkname Fn28848 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28848
func Fn28848(*base.Module, int32)

//go:linkname Fn28852 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28852
func Fn28852(*base.Module, int32) int32

//go:linkname Fn28858 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28858
func Fn28858(*base.Module, int32) int32

//go:linkname Fn28863 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28863
func Fn28863(*base.Module, int32, int32, int32)

//go:linkname Fn28865 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28865
func Fn28865(*base.Module, int32, int32, int32) int32

//go:linkname Fn28884 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28884
func Fn28884(*base.Module, int32, int32) int32

//go:linkname Fn28931 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28931
func Fn28931(*base.Module, int32, int32)

//go:linkname Fn28938 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28938
func Fn28938(*base.Module, int32, int32, int32) int32

//go:linkname Fn28954 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28954
func Fn28954(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn28967 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn28967
func Fn28967(*base.Module, int32, int32, int32, int32)

//go:linkname Fn28970 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28970
func Fn28970(*base.Module, int32, int32)

//go:linkname Fn29008 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn29008
func Fn29008(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29066 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29066
func Fn29066(*base.Module, int64, int32, int32) int64

//go:linkname Fn29102 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29102
func Fn29102(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn29103 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn29103
func Fn29103(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn29104 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29104
func Fn29104(*base.Module, int32) int32

//go:linkname Fn29107 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29107
func Fn29107(*base.Module) int32

//go:linkname Fn29130 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29130
func Fn29130(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29147 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29147
func Fn29147(*base.Module, int32)

//go:linkname Fn29154 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29154
func Fn29154(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29156 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29156
func Fn29156(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29200 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29200
func Fn29200(*base.Module, int32, int32)

//go:linkname Fn29220 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29220
func Fn29220(*base.Module, int32) int32

//go:linkname Fn29223 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29223
func Fn29223(*base.Module, int32, int32)

//go:linkname Fn29225 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29225
func Fn29225(*base.Module, int32)

//go:linkname Fn29228 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29228
func Fn29228(*base.Module, int32) int32

//go:linkname Fn29231 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29231
func Fn29231(*base.Module, int32)

//go:linkname Fn29234 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29234
func Fn29234(*base.Module, int32) int32

//go:linkname Fn29254 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29254
func Fn29254(*base.Module, int32, int32) int32

//go:linkname Fn29281 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29281
func Fn29281(*base.Module, int32) int32

//go:linkname Fn29282 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29282
func Fn29282(*base.Module, int32) int32

//go:linkname Fn29284 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29284
func Fn29284(*base.Module, int32) int32

//go:linkname Fn29285 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29285
func Fn29285(*base.Module, int32) int32

//go:linkname Fn29286 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29286
func Fn29286(*base.Module, int32) int32

//go:linkname Fn29289 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29289
func Fn29289(*base.Module, int32) int32

//go:linkname Fn29290 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29290
func Fn29290(*base.Module, int32) int32

//go:linkname Fn29291 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29291
func Fn29291(*base.Module, int32) int32

//go:linkname Fn29292 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn29292
func Fn29292(*base.Module, int32, int32)

//go:linkname Fn29302 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29302
func Fn29302(*base.Module, int32)

//go:linkname Fn29375 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29375
func Fn29375(*base.Module, int32, int32) int32

//go:linkname Fn29447 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29447
func Fn29447(*base.Module, int32, int32)

//go:linkname Fn29448 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29448
func Fn29448(*base.Module, int32, int32) int32

//go:linkname Fn29452 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29452
func Fn29452(*base.Module, int32, int32, int32)

//go:linkname Fn29483 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29483
func Fn29483(*base.Module, int32, int32)

//go:linkname Fn29503 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29503
func Fn29503(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29506 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29506
func Fn29506(*base.Module, int32, int32, int32)

//go:linkname Fn29508 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29508
func Fn29508(*base.Module, int32, int32)

//go:linkname Fn29567 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn29567
func Fn29567(*base.Module, int32, int32, int32)

//go:linkname Fn29608 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29608
func Fn29608(*base.Module, int32, int32, int32) int32

//go:linkname Fn29626 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29626
func Fn29626(*base.Module, int32)

//go:linkname Fn29662 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29662
func Fn29662(*base.Module, int32, int32, int32)

//go:linkname Fn29665 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29665
func Fn29665(*base.Module, int32, int32)

//go:linkname Fn29667 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29667
func Fn29667(*base.Module, int32) int32

//go:linkname Fn29671 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29671
func Fn29671(*base.Module, int32) int32

//go:linkname Fn29681 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29681
func Fn29681(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn29685 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29685
func Fn29685(*base.Module, int32, int32) int32

//go:linkname Fn29706 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29706
func Fn29706(*base.Module, int32) int64

//go:linkname Fn29724 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29724
func Fn29724(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29759 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29759
func Fn29759(*base.Module, int32)

//go:linkname Fn29786 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29786
func Fn29786(*base.Module, int32) int32

//go:linkname Fn29799 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29799
func Fn29799(*base.Module, int32)

//go:linkname Fn29881 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29881
func Fn29881(*base.Module, int32, int32, int32)

//go:linkname Fn29935 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29935
func Fn29935(*base.Module, int32) int32

//go:linkname Fn29940 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29940
func Fn29940(*base.Module, int32) int32

//go:linkname Fn29966 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29966
func Fn29966(*base.Module, int32) int32

//go:linkname Fn29974 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29974
func Fn29974(*base.Module, int32) int32

//go:linkname Fn30064 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30064
func Fn30064(*base.Module, int32, int32) int32

//go:linkname Fn30107 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30107
func Fn30107(*base.Module, int32, int32) int32

//go:linkname Fn30125 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30125
func Fn30125(*base.Module, int32, int32, int32) int32

//go:linkname Fn30126 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30126
func Fn30126(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30128 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30128
func Fn30128(*base.Module, int32, int32, int32)

//go:linkname Fn30130 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30130
func Fn30130(*base.Module, int32) int32

//go:linkname Fn30132 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30132
func Fn30132(*base.Module, int32)

//go:linkname Fn30163 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30163
func Fn30163(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30173 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30173
func Fn30173(*base.Module, int32) int32

//go:linkname Fn30178 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn30178
func Fn30178(*base.Module, int32, int32, int32) int32

//go:linkname Fn30179 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30179
func Fn30179(*base.Module, int32, int32) int32

//go:linkname Fn30181 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30181
func Fn30181(*base.Module) int32

//go:linkname Fn30183 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30183
func Fn30183(*base.Module, int32) int32

//go:linkname Fn30187 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30187
func Fn30187(*base.Module, int32)

//go:linkname Fn30190 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30190
func Fn30190(*base.Module, int32, int32) int32

//go:linkname Fn30201 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn30201
func Fn30201(*base.Module, int32, int32)

//go:linkname Fn30227 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30227
func Fn30227(*base.Module, int32, int32)

//go:linkname Fn30240 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30240
func Fn30240(*base.Module, int32) int32

//go:linkname Fn30247 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30247
func Fn30247(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30296 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30296
func Fn30296(*base.Module, int32, int32) int32

//go:linkname Fn30302 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30302
func Fn30302(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30309 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn30309
func Fn30309(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30311 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn30311
func Fn30311(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30314 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30314
func Fn30314(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30329 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30329
func Fn30329(*base.Module, int32) int32

//go:linkname Fn30335 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30335
func Fn30335(*base.Module, int32) int32

//go:linkname Fn30350 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30350
func Fn30350(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30393 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30393
func Fn30393(*base.Module, int32) int32

//go:linkname Fn30400 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30400
func Fn30400(*base.Module, int32) int32

//go:linkname Fn30406 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30406
func Fn30406(*base.Module, int32)

//go:linkname Fn30417 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30417
func Fn30417(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30434 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30434
func Fn30434(*base.Module, int32, int32)

//go:linkname Fn30436 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30436
func Fn30436(*base.Module, int32, int32) int32

//go:linkname Fn30439 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30439
func Fn30439(*base.Module, int32, int32) int32

//go:linkname Fn30470 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30470
func Fn30470(*base.Module, int32)

//go:linkname Fn30477 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30477
func Fn30477(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn30495 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30495
func Fn30495(*base.Module, int32) int32

//go:linkname Fn30496 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30496
func Fn30496(*base.Module, int32) int32

//go:linkname Fn30568 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30568
func Fn30568(*base.Module, int32)

//go:linkname Fn30570 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30570
func Fn30570(*base.Module, int32) int32

//go:linkname Fn30578 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30578
func Fn30578(*base.Module, int32) int32

//go:linkname Fn30585 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30585
func Fn30585(*base.Module, int32, int32, int32) int32

//go:linkname Fn30586 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30586
func Fn30586(*base.Module, int32, int32) int32

//go:linkname Fn30587 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30587
func Fn30587(*base.Module, int32, int32, int32)

//go:linkname Fn30588 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30588
func Fn30588(*base.Module, int32, int32)

//go:linkname Fn30592 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30592
func Fn30592(*base.Module, int32) int32

//go:linkname Fn30612 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30612
func Fn30612(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30616 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30616
func Fn30616(*base.Module, int32, int32)

//go:linkname Fn30649 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30649
func Fn30649(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30658 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30658
func Fn30658(*base.Module, int32, int32) int32

//go:linkname Fn30661 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30661
func Fn30661(*base.Module, int32) int32

//go:linkname Fn30672 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30672
func Fn30672(*base.Module, int32, int32) int32

//go:linkname Fn30675 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30675
func Fn30675(*base.Module, int32, int32, int32, int32)

//go:linkname Fn30678 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30678
func Fn30678(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30692 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30692
func Fn30692(*base.Module, int32) int32

//go:linkname Fn30742 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30742
func Fn30742(*base.Module, int32, int32)

//go:linkname Fn30753 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn30753
func Fn30753(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30815 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30815
func Fn30815(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30825 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn30825
func Fn30825(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn30833 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30833
func Fn30833(*base.Module, int32, int32, int32)

//go:linkname Fn30837 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30837
func Fn30837(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30851 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30851
func Fn30851(*base.Module, int32) int32

//go:linkname Fn30852 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30852
func Fn30852(*base.Module, int32)

//go:linkname Fn30862 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30862
func Fn30862(*base.Module, int32, int32) int32

//go:linkname Fn30874 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn30874
func Fn30874(*base.Module, int32, int32, int32, int32)

//go:linkname Fn30888 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30888
func Fn30888(*base.Module, int32, int32, int32)

//go:linkname Fn30889 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30889
func Fn30889(*base.Module, int32, int32, int32)

//go:linkname Fn30893 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30893
func Fn30893(*base.Module, int32, int32, int32)

//go:linkname Fn30894 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30894
func Fn30894(*base.Module, int32, int32, int32)

//go:linkname Fn30895 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30895
func Fn30895(*base.Module, int32, int32) int32

//go:linkname Fn30896 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30896
func Fn30896(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn30897 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30897
func Fn30897(*base.Module, int32, int32, int32) int32

//go:linkname Fn30899 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30899
func Fn30899(*base.Module, int32, int32)

//go:linkname Fn30905 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30905
func Fn30905(*base.Module, int32, int32)

//go:linkname Fn30911 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30911
func Fn30911(*base.Module, int32, int32, int32)

//go:linkname Fn30916 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30916
func Fn30916(*base.Module, int32, int32, int32)

//go:linkname Fn30931 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30931
func Fn30931(*base.Module, int32) int32

//go:linkname Fn30950 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30950
func Fn30950(*base.Module, int32)

//go:linkname Fn30957 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30957
func Fn30957(*base.Module, int32, int32)

//go:linkname Fn30958 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30958
func Fn30958(*base.Module, int32, int32)

//go:linkname Fn30959 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30959
func Fn30959(*base.Module, int32, int32) int32

//go:linkname Fn30960 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30960
func Fn30960(*base.Module, int32, int64)

//go:linkname Fn30961 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30961
func Fn30961(*base.Module, int32, int64)

//go:linkname Fn30962 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30962
func Fn30962(*base.Module, int32, float64)

//go:linkname Fn30964 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30964
func Fn30964(*base.Module, int32, int32)

//go:linkname Fn30976 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30976
func Fn30976(*base.Module, int32)

//go:linkname Fn30983 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30983
func Fn30983(*base.Module, int32) int32

//go:linkname Fn31011 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31011
func Fn31011(*base.Module, int32, int32) int32

//go:linkname Fn31021 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31021
func Fn31021(*base.Module, int32, int32) int32

//go:linkname Fn31041 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31041
func Fn31041(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31057 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31057
func Fn31057(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31073 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31073
func Fn31073(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31087 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31087
func Fn31087(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31135 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31135
func Fn31135(*base.Module, int32) int32

//go:linkname Fn31137 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn31137
func Fn31137(*base.Module, int32) int32

//go:linkname Fn31139 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31139
func Fn31139(*base.Module, int32)

//go:linkname Fn31233 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31233
func Fn31233(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31246 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31246
func Fn31246(*base.Module, int32) int32

//go:linkname Fn31251 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31251
func Fn31251(*base.Module, int32, int32) int32

//go:linkname Fn31252 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31252
func Fn31252(*base.Module, int32, int32) int32

//go:linkname Fn31260 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31260
func Fn31260(*base.Module)

//go:linkname Fn31268 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31268
func Fn31268(*base.Module, int32, int32) int32

//go:linkname Fn31273 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31273
func Fn31273(*base.Module, int32, int32, int32) int32

//go:linkname Fn31280 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31280
func Fn31280(*base.Module, int32, int32) int32

//go:linkname Fn31281 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31281
func Fn31281(*base.Module, int32)

//go:linkname Fn31285 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31285
func Fn31285(*base.Module) int32

//go:linkname Fn31291 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31291
func Fn31291(*base.Module, float64, float64) float64

//go:linkname Fn31292 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31292
func Fn31292(*base.Module, float64, int32) int32

//go:linkname Fn31293 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31293
func Fn31293(*base.Module, float64, float64, int32) float64

//go:linkname Fn31300 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31300
func Fn31300(*base.Module, float64) float64

//go:linkname Fn31301 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31301
func Fn31301(*base.Module, float64) float64

//go:linkname Fn31315 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31315
func Fn31315(*base.Module, float64, int32) float64

//go:linkname Fn31326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31326
func Fn31326(*base.Module, int32) int32

//go:linkname Fn31329 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31329
func Fn31329(*base.Module, int32) int32

//go:linkname Fn31340 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31340
func Fn31340(*base.Module, int32, int32)

//go:linkname Fn31348 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31348
func Fn31348(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31359 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31359
func Fn31359(*base.Module, int32, int64)

//go:linkname Fn31361 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31361
func Fn31361(*base.Module, int32, int32, int32, int64) int64

//go:linkname Fn31366 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31366
func Fn31366(*base.Module, int32, int32, int32) int32

//go:linkname Fn31367 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31367
func Fn31367(*base.Module, int32, int32, int32) int32

//go:linkname Fn31369 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31369
func Fn31369(*base.Module, int32, int32) int32

//go:linkname Fn31370 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31370
func Fn31370(*base.Module, int32, int32) int32

//go:linkname Fn31371 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31371
func Fn31371(*base.Module, int32, int32) int32

//go:linkname Fn31372 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31372
func Fn31372(*base.Module, int32) int32

//go:linkname Fn31380 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31380
func Fn31380(*base.Module, int32) int32

//go:linkname Fn31382 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31382
func Fn31382(*base.Module, int32, int32, int32) int32

//go:linkname Fn31387 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31387
func Fn31387(*base.Module, int32, int32, int32) float64

//go:linkname Fn31392 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31392
func Fn31392(*base.Module, int32) int32

//go:linkname Fn31393 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31393
func Fn31393(*base.Module, int32)

//go:linkname Fn31394 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31394
func Fn31394(*base.Module, int32, int32) int32

//go:linkname Fn31414 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31414
func Fn31414(*base.Module, int32, int64, int64, int32)

//go:linkname Fn31416 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31416
func Fn31416(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn31420 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31420
func Fn31420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31421 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31421
func Fn31421(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31425 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31425
func Fn31425(*base.Module, int32, int32)

//go:linkname Fn31426 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31426
func Fn31426(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31427 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31427
func Fn31427(*base.Module, int32, int32) int32

//go:linkname Fn31428 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31428
func Fn31428(*base.Module, int32, int32) int32

//go:linkname Fn31430 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31430
func Fn31430(*base.Module, int32, int32) int32

//go:linkname Fn31438 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31438
func Fn31438(*base.Module, int32, int32)

//go:linkname Fn31439 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31439
func Fn31439(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31454 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31454
func Fn31454(*base.Module, int32, int32) int32

//go:linkname Fn31459 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31459
func Fn31459(*base.Module, int32, int32) int32

//go:linkname Fn31460 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31460
func Fn31460(*base.Module, int32, int32) int32

//go:linkname Fn31461 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31461
func Fn31461(*base.Module, int32, int32, int32) int32

//go:linkname Fn31464 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31464
func Fn31464(*base.Module, int32, int32) int32

//go:linkname Fn31471 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31471
func Fn31471(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31475 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31475
func Fn31475(*base.Module, int32, int32, int32) int32

//go:linkname Fn31482 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31482
func Fn31482(*base.Module, int32, int32, int32)

//go:linkname Fn31483 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31483
func Fn31483(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31484 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31484
func Fn31484(*base.Module, int32, int32, int32)

//go:linkname Fn31485 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31485
func Fn31485(*base.Module, int32, int32) int32

//go:linkname Fn31487 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31487
func Fn31487(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31488 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31488
func Fn31488(*base.Module, int32, int32) int32

//go:linkname Fn31492 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31492
func Fn31492(*base.Module, int32, int32)

//go:linkname Fn31501 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31501
func Fn31501(*base.Module, int32, int32) int32

//go:linkname Fn31504 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31504
func Fn31504(*base.Module, int32, int32, int32)

//go:linkname Fn31505 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31505
func Fn31505(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31511 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31511
func Fn31511(*base.Module, int32, int32)

//go:linkname Fn31512 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31512
func Fn31512(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31516 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31516
func Fn31516(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31517 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31517
func Fn31517(*base.Module, int32, int32, int32)

//go:linkname Fn31518 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31518
func Fn31518(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31519 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31519
func Fn31519(*base.Module, int32, int32, int32)

//go:linkname Fn31528 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31528
func Fn31528(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31536 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31536
func Fn31536(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31537 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31537
func Fn31537(*base.Module, int32, int32, int32) int32

//go:linkname Fn31538 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31538
func Fn31538(*base.Module, int32, int32, int32) int32

//go:linkname Fn31543 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31543
func Fn31543(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31544 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31544
func Fn31544(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31578 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31578
func Fn31578(*base.Module, int32, int32)

//go:linkname Fn31582 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31582
func Fn31582(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31586 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31586
func Fn31586(*base.Module, int32, int32, int32)

//go:linkname Fn31591 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31591
func Fn31591(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31592 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31592
func Fn31592(*base.Module, int32, int32, int32) int32

//go:linkname Fn31606 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31606
func Fn31606(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31613 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31613
func Fn31613(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31615 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31615
func Fn31615(*base.Module, int32, int32)

//go:linkname Fn31624 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31624
func Fn31624(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31625 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31625
func Fn31625(*base.Module, int32, int32, int32)

//go:linkname Fn31628 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31628
func Fn31628(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31630 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31630
func Fn31630(*base.Module, int32, int32) int32

//go:linkname Fn31631 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31631
func Fn31631(*base.Module, int32, int32) int32

//go:linkname Fn31633 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31633
func Fn31633(*base.Module, int32, int32) int32

//go:linkname Fn31637 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31637
func Fn31637(*base.Module, int32, int32, int32)

//go:linkname Fn31639 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31639
func Fn31639(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31640 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31640
func Fn31640(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31645 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31645
func Fn31645(*base.Module, int32, int32, int32, int32, int32) int64

//go:linkname Fn31648 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31648
func Fn31648(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31653 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31653
func Fn31653(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31657 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31657
func Fn31657(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31658 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31658
func Fn31658(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31661 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31661
func Fn31661(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31662 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31662
func Fn31662(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31663 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31663
func Fn31663(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31664 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31664
func Fn31664(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31665 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31665
func Fn31665(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31671 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31671
func Fn31671(*base.Module, int32, int32, int32) int32

//go:linkname Fn31672 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31672
func Fn31672(*base.Module, int32, int32, int32) int32

//go:linkname Fn31673 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31673
func Fn31673(*base.Module, int32, int32, int32) int32

//go:linkname Fn31674 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31674
func Fn31674(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31681 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31681
func Fn31681(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31682 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31682
func Fn31682(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31684 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31684
func Fn31684(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31690 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31690
func Fn31690(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31691 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31691
func Fn31691(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31692 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31692
func Fn31692(*base.Module, int32, int32)

//go:linkname Fn31694 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31694
func Fn31694(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31695 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31695
func Fn31695(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31696 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31696
func Fn31696(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31706 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31706
func Fn31706(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn31707 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31707
func Fn31707(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn31708 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31708
func Fn31708(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31715 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31715
func Fn31715(*base.Module, int32, int32) int32

//go:linkname Fn31717 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31717
func Fn31717(*base.Module, int32, int32) int32

//go:linkname Fn31718 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31718
func Fn31718(*base.Module, int32, int32) int32

//go:linkname Fn31719 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31719
func Fn31719(*base.Module, int32, int32) int32

//go:linkname Fn31726 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31726
func Fn31726(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31732 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31732
func Fn31732(*base.Module, int32, int32, int32) int32

//go:linkname Fn31733 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31733
func Fn31733(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31738 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31738
func Fn31738(*base.Module, int32, int32, int32)

//go:linkname Fn31743 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31743
func Fn31743(*base.Module, int32, int32, int32) int32

//go:linkname Fn31752 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31752
func Fn31752(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31753 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31753
func Fn31753(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31762 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31762
func Fn31762(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31768 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31768
func Fn31768(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31770 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31770
func Fn31770(*base.Module, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31773 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31773
func Fn31773(*base.Module, int32, int32, int32, int64, int32, int32)

//go:linkname Fn31774 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31774
func Fn31774(*base.Module, int32, int32, int32)

//go:linkname Fn31784 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31784
func Fn31784(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31786 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31786
func Fn31786(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31788 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31788
func Fn31788(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31789 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31789
func Fn31789(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31790 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31790
func Fn31790(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn31791 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31791
func Fn31791(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31792 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31792
func Fn31792(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31794 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31794
func Fn31794(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31795 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31795
func Fn31795(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31796 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31796
func Fn31796(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31797 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31797
func Fn31797(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31799 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31799
func Fn31799(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31803 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31803
func Fn31803(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31806 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31806
func Fn31806(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31807 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31807
func Fn31807(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31809 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31809
func Fn31809(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31813 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31813
func Fn31813(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31814 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31814
func Fn31814(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31815 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31815
func Fn31815(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31817 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31817
func Fn31817(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31820 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31820
func Fn31820(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31821 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31821
func Fn31821(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31823 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31823
func Fn31823(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31824 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31824
func Fn31824(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31825 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31825
func Fn31825(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31826 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31826
func Fn31826(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31828 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31828
func Fn31828(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31829 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31829
func Fn31829(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31830 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31830
func Fn31830(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31837 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31837
func Fn31837(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31842 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31842
func Fn31842(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31851 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31851
func Fn31851(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31852 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31852
func Fn31852(*base.Module, int32, int32, int32, int32, int64)

//go:linkname Fn31853 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31853
func Fn31853(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31855 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31855
func Fn31855(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31856 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31856
func Fn31856(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31861 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31861
func Fn31861(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31862 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31862
func Fn31862(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31864 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31864
func Fn31864(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31865 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31865
func Fn31865(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31867 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31867
func Fn31867(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31869 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31869
func Fn31869(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31870 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31870
func Fn31870(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31871 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31871
func Fn31871(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31874 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31874
func Fn31874(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31878 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31878
func Fn31878(*base.Module, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31890 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31890
func Fn31890(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31892 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31892
func Fn31892(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31893 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31893
func Fn31893(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31894 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31894
func Fn31894(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31895 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31895
func Fn31895(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31896 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31896
func Fn31896(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31898 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31898
func Fn31898(*base.Module, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31899 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31899
func Fn31899(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31901 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31901
func Fn31901(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31902 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31902
func Fn31902(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31907 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31907
func Fn31907(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31915 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31915
func Fn31915(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31916 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31916
func Fn31916(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31921 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31921
func Fn31921(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31922 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31922
func Fn31922(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31927 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31927
func Fn31927(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31928 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31928
func Fn31928(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31930 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31930
func Fn31930(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31931 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31931
func Fn31931(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31932 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31932
func Fn31932(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31934 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31934
func Fn31934(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31935 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31935
func Fn31935(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31937 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31937
func Fn31937(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31938 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31938
func Fn31938(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31939 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31939
func Fn31939(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31941 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31941
func Fn31941(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31942 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31942
func Fn31942(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31943 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31943
func Fn31943(*base.Module, int32, int32, int32) int32

//go:linkname Fn31944 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31944
func Fn31944(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31946 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31946
func Fn31946(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31947 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31947
func Fn31947(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31948 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31948
func Fn31948(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31949 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31949
func Fn31949(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31950 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31950
func Fn31950(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31952 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31952
func Fn31952(*base.Module, int32, int32) int32

//go:linkname Fn31953 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31953
func Fn31953(*base.Module, int32, int32, int32) int32

//go:linkname Fn31954 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31954
func Fn31954(*base.Module, int32, int32) int32

//go:linkname Fn31955 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31955
func Fn31955(*base.Module, int32, int32, int32) int32

//go:linkname Fn31957 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31957
func Fn31957(*base.Module, int32, int32) int32

//go:linkname Fn31958 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31958
func Fn31958(*base.Module, int32, int32) int32

//go:linkname Fn31959 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31959
func Fn31959(*base.Module, int32, int32, int32)

//go:linkname Fn31961 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31961
func Fn31961(*base.Module, int32, int32) int32

//go:linkname Fn31962 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31962
func Fn31962(*base.Module, int32, int32) int32

//go:linkname Fn31963 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31963
func Fn31963(*base.Module, int32, int32) int32

//go:linkname Fn31964 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31964
func Fn31964(*base.Module, int32, int32, int32)

//go:linkname Fn31967 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31967
func Fn31967(*base.Module, int32, int32) int32

//go:linkname Fn31968 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31968
func Fn31968(*base.Module, int32, int32) int32

//go:linkname Fn31969 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31969
func Fn31969(*base.Module, int32, int32, int32)

//go:linkname Fn31970 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31970
func Fn31970(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31976 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31976
func Fn31976(*base.Module, int32, int32, int32) int32

//go:linkname Fn31979 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31979
func Fn31979(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31980 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31980
func Fn31980(*base.Module, int32, int32, int32)

//go:linkname Fn31982 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31982
func Fn31982(*base.Module, int32, int32, int32) int32

//go:linkname Fn31992 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31992
func Fn31992(*base.Module, int32, int32, int32, int32, int32, int32) int64

//go:linkname Fn31993 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31993
func Fn31993(*base.Module, int32, int32, int32) int32

//go:linkname Fn31997 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31997
func Fn31997(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32000 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn32000
func Fn32000(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32002 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32002
func Fn32002(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32005 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32005
func Fn32005(*base.Module, int32, int32, int32) int32

//go:linkname Fn32008 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32008
func Fn32008(*base.Module, int32, int32, int32) int64

//go:linkname Fn32015 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn32015
func Fn32015(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32022 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32022
func Fn32022(*base.Module, int32, int32, int32) int32

//go:linkname Fn32030 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32030
func Fn32030(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32033 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32033
func Fn32033(*base.Module, int32, int32, int32)

//go:linkname Fn32034 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32034
func Fn32034(*base.Module, int32, int32, int32)

//go:linkname Fn32039 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32039
func Fn32039(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32044 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32044
func Fn32044(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32046 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32046
func Fn32046(*base.Module, int32, int32)

//go:linkname Fn32049 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32049
func Fn32049(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32050 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32050
func Fn32050(*base.Module, int32, int32, int32)

//go:linkname Fn32051 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32051
func Fn32051(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32053 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32053
func Fn32053(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32054 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32054
func Fn32054(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32060 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32060
func Fn32060(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32066 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32066
func Fn32066(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32067 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32067
func Fn32067(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32073 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32073
func Fn32073(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32074 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32074
func Fn32074(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32078 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32078
func Fn32078(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32079 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32079
func Fn32079(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32080 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32080
func Fn32080(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32087 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32087
func Fn32087(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32088 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32088
func Fn32088(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32091 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32091
func Fn32091(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32092 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32092
func Fn32092(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32093 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32093
func Fn32093(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32098 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32098
func Fn32098(*base.Module, int32, int32, int32) int32

//go:linkname Fn32099 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32099
func Fn32099(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32100 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32100
func Fn32100(*base.Module, int32, int32, int32)

//go:linkname Fn32104 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn32104
func Fn32104(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32108 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32108
func Fn32108(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32109 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32109
func Fn32109(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32111 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32111
func Fn32111(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32114 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32114
func Fn32114(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32116 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32116
func Fn32116(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32136 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32136
func Fn32136(*base.Module, int32, int32) int32

//go:linkname Fn32137 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32137
func Fn32137(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32142 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32142
func Fn32142(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32144 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32144
func Fn32144(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32145 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32145
func Fn32145(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32146 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32146
func Fn32146(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32147 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32147
func Fn32147(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32148 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32148
func Fn32148(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32149 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32149
func Fn32149(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32150 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32150
func Fn32150(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32151 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32151
func Fn32151(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn32153 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32153
func Fn32153(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32155 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32155
func Fn32155(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32156 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32156
func Fn32156(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32157 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32157
func Fn32157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32158 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32158
func Fn32158(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32159 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32159
func Fn32159(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32160 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32160
func Fn32160(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32161 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32161
func Fn32161(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32162 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32162
func Fn32162(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32164 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32164
func Fn32164(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32168 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32168
func Fn32168(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32169 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32169
func Fn32169(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32170 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32170
func Fn32170(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32172 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32172
func Fn32172(*base.Module, int32, int32, int32, int32, int64, int32) int32

//go:linkname Fn32173 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32173
func Fn32173(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32174 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32174
func Fn32174(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32175 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32175
func Fn32175(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32176 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32176
func Fn32176(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32177 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32177
func Fn32177(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32178 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32178
func Fn32178(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32179 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32179
func Fn32179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32180 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32180
func Fn32180(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32181 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32181
func Fn32181(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32182 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32182
func Fn32182(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32183 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32183
func Fn32183(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32184 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32184
func Fn32184(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32185 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32185
func Fn32185(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32186 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32186
func Fn32186(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32187 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32187
func Fn32187(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32188 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32188
func Fn32188(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32189 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32189
func Fn32189(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32190 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32190
func Fn32190(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32191 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32191
func Fn32191(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32193 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32193
func Fn32193(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32194 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32194
func Fn32194(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32195 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32195
func Fn32195(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32196 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32196
func Fn32196(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32197 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32197
func Fn32197(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32198 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32198
func Fn32198(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32199 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32199
func Fn32199(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32200 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32200
func Fn32200(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32201 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32201
func Fn32201(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32203 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32203
func Fn32203(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32204 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32204
func Fn32204(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32205 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32205
func Fn32205(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32206 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32206
func Fn32206(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32207 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32207
func Fn32207(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32208 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32208
func Fn32208(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32209 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32209
func Fn32209(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32210 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32210
func Fn32210(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32211 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32211
func Fn32211(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32212 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32212
func Fn32212(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32214 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32214
func Fn32214(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32216 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32216
func Fn32216(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32217 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32217
func Fn32217(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32218 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32218
func Fn32218(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32219 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32219
func Fn32219(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32221 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32221
func Fn32221(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32222 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32222
func Fn32222(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32223 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32223
func Fn32223(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32224 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32224
func Fn32224(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32225 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32225
func Fn32225(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32226 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32226
func Fn32226(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32229 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32229
func Fn32229(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32235 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32235
func Fn32235(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32237 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32237
func Fn32237(*base.Module, int32, int32)

//go:linkname Fn32238 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32238
func Fn32238(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32239 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32239
func Fn32239(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32241 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32241
func Fn32241(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32242 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32242
func Fn32242(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32248 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32248
func Fn32248(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32250 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32250
func Fn32250(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32252 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32252
func Fn32252(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32253 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32253
func Fn32253(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32255 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn32255
func Fn32255(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32257 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn32257
func Fn32257(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32265 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32265
func Fn32265(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32270 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32270
func Fn32270(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32274 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32274
func Fn32274(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32282 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn32282
func Fn32282(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32285 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32285
func Fn32285(*base.Module, int32, int32, int32)

//go:linkname Fn32286 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32286
func Fn32286(*base.Module, int32, int32, int32)

//go:linkname Fn32288 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32288
func Fn32288(*base.Module, int32, int32) int32

//go:linkname Fn32291 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32291
func Fn32291(*base.Module, int32, int32, int32) int32
