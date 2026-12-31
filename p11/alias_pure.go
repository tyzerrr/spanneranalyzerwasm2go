//go:build !arm64 && !amd64

package p11

import (
	base "github.com/tyzerrr/spanneranalyzerwasm2go/base"
	_ "unsafe"
)

//go:linkname Fn60 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn60
func Fn60(*base.Module, int32, int32)

//go:linkname Fn67 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn67
func Fn67(*base.Module, int32, int32) int32

//go:linkname Fn74 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn74
func Fn74(*base.Module, int32, int64)

//go:linkname Fn85 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn85
func Fn85(*base.Module, int32, int32, int32) int32

//go:linkname Fn90 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn90
func Fn90(*base.Module, int32, int32)

//go:linkname Fn93 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn93
func Fn93(*base.Module, int32, int32)

//go:linkname Fn94 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn94
func Fn94(*base.Module, int32, int32)

//go:linkname Fn95 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn95
func Fn95(*base.Module, int32)

//go:linkname Fn103 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn103
func Fn103(*base.Module, int32) int32

//go:linkname Fn112 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn112
func Fn112(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn113 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn113
func Fn113(*base.Module, int32, int32)

//go:linkname Fn114 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn114
func Fn114(*base.Module, int32, int32) int32

//go:linkname Fn115 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn115
func Fn115(*base.Module, int32, int32) int32

//go:linkname Fn120 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn120
func Fn120(*base.Module, int32, int32, int32, int32)

//go:linkname Fn123 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn123
func Fn123(*base.Module, int32, int32)

//go:linkname Fn125 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn125
func Fn125(*base.Module, int32)

//go:linkname Fn128 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn128
func Fn128(*base.Module, int32) int32

//go:linkname Fn132 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn132
func Fn132(*base.Module, int32, int32) int32

//go:linkname Fn139 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn139
func Fn139(*base.Module, int32, int32, int32)

//go:linkname Fn140 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn140
func Fn140(*base.Module, int32) int32

//go:linkname Fn141 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn141
func Fn141(*base.Module, int32, int32) int32

//go:linkname Fn145 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn145
func Fn145(*base.Module, int32, int32, int32) int32

//go:linkname Fn146 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn146
func Fn146(*base.Module, int32, int32)

//go:linkname Fn147 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn147
func Fn147(*base.Module, int32) int32

//go:linkname Fn153 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn153
func Fn153(*base.Module, int64, int64, int32) int32

//go:linkname Fn154 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn154
func Fn154(*base.Module, int32)

//go:linkname Fn168 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn168
func Fn168(*base.Module, int32, int32, int32) int32

//go:linkname Fn179 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn179
func Fn179(*base.Module, int32, int32, int32) int32

//go:linkname Fn181 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn181
func Fn181(*base.Module, int32)

//go:linkname Fn182 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn182
func Fn182(*base.Module, int32, int32) int32

//go:linkname Fn183 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn183
func Fn183(*base.Module, int32, int32)

//go:linkname Fn185 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn185
func Fn185(*base.Module, int32, int32) int32

//go:linkname Fn187 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn187
func Fn187(*base.Module, int32, int32)

//go:linkname Fn189 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn189
func Fn189(*base.Module, int32, int32) int32

//go:linkname Fn190 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn190
func Fn190(*base.Module, int32, int32, int32) int32

//go:linkname Fn193 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn193
func Fn193(*base.Module, int32)

//go:linkname Fn195 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn195
func Fn195(*base.Module, int32, int32) int32

//go:linkname Fn199 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn199
func Fn199(*base.Module, int32, int32)

//go:linkname Fn208 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn208
func Fn208(*base.Module, int32, int32, int32) int32

//go:linkname Fn209 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn209
func Fn209(*base.Module, int32)

//go:linkname Fn214 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn214
func Fn214(*base.Module, int32) int32

//go:linkname Fn215 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn215
func Fn215(*base.Module, int32)

//go:linkname Fn216 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn216
func Fn216(*base.Module, int32, int32) int32

//go:linkname Fn219 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn219
func Fn219(*base.Module, int32, int32) int32

//go:linkname Fn222 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn222
func Fn222(*base.Module, int32)

//go:linkname Fn223 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn223
func Fn223(*base.Module, int32) int32

//go:linkname Fn225 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn225
func Fn225(*base.Module, int32)

//go:linkname Fn227 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn227
func Fn227(*base.Module, int32)

//go:linkname Fn238 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn238
func Fn238(*base.Module, int32, int32)

//go:linkname Fn243 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn243
func Fn243(*base.Module, int32, int32)

//go:linkname Fn247 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn247
func Fn247(*base.Module, int32, int32, int32)

//go:linkname Fn248 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn248
func Fn248(*base.Module, int32, int32) int32

//go:linkname Fn255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn255
func Fn255(*base.Module, int32, int32)

//go:linkname Fn259 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn259
func Fn259(*base.Module, int32, int32) int32

//go:linkname Fn261 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn261
func Fn261(*base.Module, int32, int32)

//go:linkname Fn262 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn262
func Fn262(*base.Module, int32, int32) int32

//go:linkname Fn276 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn276
func Fn276(*base.Module, int32) int32

//go:linkname Fn285 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn285
func Fn285(*base.Module, int32, int32) int32

//go:linkname Fn288 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn288
func Fn288(*base.Module, int64, int32, int32) int64

//go:linkname Fn293 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn293
func Fn293(*base.Module, int32, int32) int32

//go:linkname Fn297 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn297
func Fn297(*base.Module, int32, int32)

//go:linkname Fn301 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn301
func Fn301(*base.Module, int32, int32, int32) int32

//go:linkname Fn302 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn302
func Fn302(*base.Module, int32, int32, int32)

//go:linkname Fn314 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn314
func Fn314(*base.Module, int32, int32, int32) int32

//go:linkname Fn323 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn323
func Fn323(*base.Module, int32)

//go:linkname Fn326 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn326
func Fn326(*base.Module, int32)

//go:linkname Fn330 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn330
func Fn330(*base.Module, int32)

//go:linkname Fn333 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn333
func Fn333(*base.Module, int32, int32, int32) int32

//go:linkname Fn338 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn338
func Fn338(*base.Module, int32, int32)

//go:linkname Fn339 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn339
func Fn339(*base.Module, int32, int32, int32)

//go:linkname Fn341 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn341
func Fn341(*base.Module, int32)

//go:linkname Fn342 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn342
func Fn342(*base.Module, int32, int32, int32)

//go:linkname Fn343 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn343
func Fn343(*base.Module, int32, int32, int32, int32)

//go:linkname Fn345 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn345
func Fn345(*base.Module, int32, int32, int32, int32)

//go:linkname Fn349 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn349
func Fn349(*base.Module, int32, int32)

//go:linkname Fn350 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn350
func Fn350(*base.Module, int32, int32, int32, int32)

//go:linkname Fn351 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn351
func Fn351(*base.Module, int32, int32, int32)

//go:linkname Fn352 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn352
func Fn352(*base.Module, int32, int32, int32)

//go:linkname Fn353 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn353
func Fn353(*base.Module, int32, int32)

//go:linkname Fn355 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn355
func Fn355(*base.Module, int32) int32

//go:linkname Fn356 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn356
func Fn356(*base.Module, int32, int32)

//go:linkname Fn362 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn362
func Fn362(*base.Module, int32, int32) int32

//go:linkname Fn363 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn363
func Fn363(*base.Module, int32, int32, int32, int32)

//go:linkname Fn368 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn368
func Fn368(*base.Module, int32, int32, int32)

//go:linkname Fn369 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn369
func Fn369(*base.Module, int32, int32, int32)

//go:linkname Fn374 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn374
func Fn374(*base.Module, int32, int32)

//go:linkname Fn376 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn376
func Fn376(*base.Module, int32, int32) int32

//go:linkname Fn384 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn384
func Fn384(*base.Module, int32, int32) int32

//go:linkname Fn392 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn392
func Fn392(*base.Module, int32, int32, int32)

//go:linkname Fn393 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn393
func Fn393(*base.Module, int32, int32)

//go:linkname Fn394 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn394
func Fn394(*base.Module, int32, int32, int32, int32)

//go:linkname Fn420 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn420
func Fn420(*base.Module, int32, int32, int32)

//go:linkname Fn421 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn421
func Fn421(*base.Module, int32, int32, int32)

//go:linkname Fn422 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn422
func Fn422(*base.Module, int32, int32) int32

//go:linkname Fn428 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn428
func Fn428(*base.Module, int32, int32)

//go:linkname Fn432 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn432
func Fn432(*base.Module, int32) int32

//go:linkname Fn433 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn433
func Fn433(*base.Module, int32, int32)

//go:linkname Fn435 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn435
func Fn435(*base.Module, int32, int32)

//go:linkname Fn445 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn445
func Fn445(*base.Module, int32) int32

//go:linkname Fn447 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn447
func Fn447(*base.Module, int32, int32) int32

//go:linkname Fn459 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn459
func Fn459(*base.Module, int32, int32)

//go:linkname Fn467 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn467
func Fn467(*base.Module, int32, int32) int32

//go:linkname Fn471 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn471
func Fn471(*base.Module, int32, int32) int32

//go:linkname Fn492 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn492
func Fn492(*base.Module, int32, int32, int32) int32

//go:linkname Fn495 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn495
func Fn495(*base.Module, int32, int32, int32)

//go:linkname Fn506 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn506
func Fn506(*base.Module, int32, int32) int32

//go:linkname Fn509 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn509
func Fn509(*base.Module, int32, int32)

//go:linkname Fn510 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn510
func Fn510(*base.Module, int32) int32

//go:linkname Fn512 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn512
func Fn512(*base.Module, int32, int32, int32)

//go:linkname Fn513 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn513
func Fn513(*base.Module, int32, int32)

//go:linkname Fn520 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn520
func Fn520(*base.Module, int32, int32) int32

//go:linkname Fn528 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn528
func Fn528(*base.Module, int32, int32, int32)

//go:linkname Fn529 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn529
func Fn529(*base.Module, int32, int32, int32)

//go:linkname Fn536 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn536
func Fn536(*base.Module, int32, int32, int32)

//go:linkname Fn541 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn541
func Fn541(*base.Module, int32)

//go:linkname Fn542 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn542
func Fn542(*base.Module, int32)

//go:linkname Fn543 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn543
func Fn543(*base.Module, int32, int32)

//go:linkname Fn565 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn565
func Fn565(*base.Module, int32, int32) int32

//go:linkname Fn579 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn579
func Fn579(*base.Module, int32) int32

//go:linkname Fn582 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn582
func Fn582(*base.Module, int32)

//go:linkname Fn583 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn583
func Fn583(*base.Module, int32, int32, int32)

//go:linkname Fn593 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn593
func Fn593(*base.Module, int32, int32, int32)

//go:linkname Fn594 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn594
func Fn594(*base.Module, int32, int32, int32)

//go:linkname Fn598 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn598
func Fn598(*base.Module, int32) int32

//go:linkname Fn599 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn599
func Fn599(*base.Module, int32) int32

//go:linkname Fn603 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn603
func Fn603(*base.Module, int32) int32

//go:linkname Fn604 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn604
func Fn604(*base.Module, int32)

//go:linkname Fn607 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn607
func Fn607(*base.Module, int32) int32

//go:linkname Fn610 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn610
func Fn610(*base.Module, int32)

//go:linkname Fn616 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn616
func Fn616(*base.Module, int32, int32)

//go:linkname Fn617 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn617
func Fn617(*base.Module, int32, int32) int32

//go:linkname Fn618 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn618
func Fn618(*base.Module, int32)

//go:linkname Fn629 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn629
func Fn629(*base.Module, int32, int32)

//go:linkname Fn630 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn630
func Fn630(*base.Module, int32, int32)

//go:linkname Fn633 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn633
func Fn633(*base.Module, int32, int32)

//go:linkname Fn641 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn641
func Fn641(*base.Module, int32) int32

//go:linkname Fn660 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn660
func Fn660(*base.Module, int32) int32

//go:linkname Fn662 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn662
func Fn662(*base.Module, int32, int32) int32

//go:linkname Fn664 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn664
func Fn664(*base.Module, int32)

//go:linkname Fn672 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn672
func Fn672(*base.Module, int32)

//go:linkname Fn674 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn674
func Fn674(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn677 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn677
func Fn677(*base.Module, int32)

//go:linkname Fn678 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn678
func Fn678(*base.Module, int32) int32

//go:linkname Fn680 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn680
func Fn680(*base.Module, int32, int32) int32

//go:linkname Fn695 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn695
func Fn695(*base.Module, int32, int32, int32) int32

//go:linkname Fn703 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn703
func Fn703(*base.Module, int32)

//go:linkname Fn715 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn715
func Fn715(*base.Module, int64, int32) int32

//go:linkname Fn719 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn719
func Fn719(*base.Module, int32) int32

//go:linkname Fn723 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn723
func Fn723(*base.Module, int32)

//go:linkname Fn724 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn724
func Fn724(*base.Module, int32)

//go:linkname Fn749 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn749
func Fn749(*base.Module, int32) int32

//go:linkname Fn776 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn776
func Fn776(*base.Module, int32, int32, int32)

//go:linkname Fn784 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn784
func Fn784(*base.Module, int32, int32)

//go:linkname Fn785 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn785
func Fn785(*base.Module, int32)

//go:linkname Fn797 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn797
func Fn797(*base.Module, int32, int32, int32)

//go:linkname Fn800 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn800
func Fn800(*base.Module, int32, int32, int32, int32)

//go:linkname Fn803 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn803
func Fn803(*base.Module, int32, int32, int32, int32)

//go:linkname Fn806 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn806
func Fn806(*base.Module, int32, int32) int32

//go:linkname Fn809 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn809
func Fn809(*base.Module, int32, int32, int32)

//go:linkname Fn812 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn812
func Fn812(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn814 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn814
func Fn814(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn821 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn821
func Fn821(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn828 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn828
func Fn828(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn924 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn924
func Fn924(*base.Module, int32, int32, int32, int32)

//go:linkname Fn963 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn963
func Fn963(*base.Module, int32, int32) int32

//go:linkname Fn969 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn969
func Fn969(*base.Module, int32, int32)

//go:linkname Fn970 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn970
func Fn970(*base.Module, int32, int32)

//go:linkname Fn978 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn978
func Fn978(*base.Module, int32, int32, int32) int32

//go:linkname Fn984 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn984
func Fn984(*base.Module, int32, int32)

//go:linkname Fn994 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn994
func Fn994(*base.Module, int32, int32)

//go:linkname Fn1012 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1012
func Fn1012(*base.Module, int32, int32, int32) int32

//go:linkname Fn1015 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1015
func Fn1015(*base.Module, int32, int32)

//go:linkname Fn1018 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1018
func Fn1018(*base.Module, int32)

//go:linkname Fn1036 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1036
func Fn1036(*base.Module, int32, int32)

//go:linkname Fn1040 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1040
func Fn1040(*base.Module, int32, int32)

//go:linkname Fn1050 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1050
func Fn1050(*base.Module, int32) int32

//go:linkname Fn1057 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1057
func Fn1057(*base.Module, int32) int32

//go:linkname Fn1066 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1066
func Fn1066(*base.Module, int32, int32)

//go:linkname Fn1067 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1067
func Fn1067(*base.Module, int32)

//go:linkname Fn1089 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1089
func Fn1089(*base.Module, int32, int32) int32

//go:linkname Fn1090 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1090
func Fn1090(*base.Module, int32) int32

//go:linkname Fn1096 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1096
func Fn1096(*base.Module, int32)

//go:linkname Fn1104 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1104
func Fn1104(*base.Module, int32, int32, int32)

//go:linkname Fn1124 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1124
func Fn1124(*base.Module, int32, int32, int32)

//go:linkname Fn1146 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1146
func Fn1146(*base.Module, int32)

//go:linkname Fn1147 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1147
func Fn1147(*base.Module, int32)

//go:linkname Fn1151 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1151
func Fn1151(*base.Module, int32) int32

//go:linkname Fn1152 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1152
func Fn1152(*base.Module, int32)

//go:linkname Fn1153 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1153
func Fn1153(*base.Module, int32)

//go:linkname Fn1170 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1170
func Fn1170(*base.Module, int32, int32) int32

//go:linkname Fn1181 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1181
func Fn1181(*base.Module, int32)

//go:linkname Fn1203 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1203
func Fn1203(*base.Module, int32) int32

//go:linkname Fn1219 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1219
func Fn1219(*base.Module, int32, int32)

//go:linkname Fn1227 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1227
func Fn1227(*base.Module, int32, int32)

//go:linkname Fn1228 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1228
func Fn1228(*base.Module, int32, int32) int32

//go:linkname Fn1229 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1229
func Fn1229(*base.Module, int32, int32) int32

//go:linkname Fn1230 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1230
func Fn1230(*base.Module, int32, int32) int32

//go:linkname Fn1247 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1247
func Fn1247(*base.Module, int32, int32, int32) int32

//go:linkname Fn1251 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1251
func Fn1251(*base.Module, int32, int32) int32

//go:linkname Fn1279 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1279
func Fn1279(*base.Module, int32, int32, int32)

//go:linkname Fn1335 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1335
func Fn1335(*base.Module, int32, int32)

//go:linkname Fn1344 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1344
func Fn1344(*base.Module, int32, int32) int32

//go:linkname Fn1377 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1377
func Fn1377(*base.Module, int32)

//go:linkname Fn1606 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1606
func Fn1606(*base.Module, int32)

//go:linkname Fn1609 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1609
func Fn1609(*base.Module, int32)

//go:linkname Fn1623 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1623
func Fn1623(*base.Module, int32, int32, int32)

//go:linkname Fn1626 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1626
func Fn1626(*base.Module, int32, int32, int32)

//go:linkname Fn1653 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1653
func Fn1653(*base.Module, int32, int32)

//go:linkname Fn1654 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn1654
func Fn1654(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1664 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1664
func Fn1664(*base.Module, int32)

//go:linkname Fn1677 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1677
func Fn1677(*base.Module, int32, int32)

//go:linkname Fn1679 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1679
func Fn1679(*base.Module, int32, int32)

//go:linkname Fn1683 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1683
func Fn1683(*base.Module, int32, int32) int32

//go:linkname Fn1687 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1687
func Fn1687(*base.Module, int32, int32)

//go:linkname Fn1700 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1700
func Fn1700(*base.Module, int32) int32

//go:linkname Fn1704 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1704
func Fn1704(*base.Module, int32, int32)

//go:linkname Fn1708 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1708
func Fn1708(*base.Module, int32, int32, int32) int32

//go:linkname Fn1711 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1711
func Fn1711(*base.Module, int64, int32, int32) int64

//go:linkname Fn1712 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1712
func Fn1712(*base.Module, int64, int32, int32) int64

//go:linkname Fn1715 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1715
func Fn1715(*base.Module, int32)

//go:linkname Fn1716 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1716
func Fn1716(*base.Module, int32) int32

//go:linkname Fn1720 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1720
func Fn1720(*base.Module, int32) int32

//go:linkname Fn1741 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1741
func Fn1741(*base.Module, int32)

//go:linkname Fn1744 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1744
func Fn1744(*base.Module, int32, int32)

//go:linkname Fn1766 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1766
func Fn1766(*base.Module, int32)

//go:linkname Fn1769 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1769
func Fn1769(*base.Module, int32)

//go:linkname Fn1770 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1770
func Fn1770(*base.Module, int32) int32

//go:linkname Fn1793 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1793
func Fn1793(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn1807 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1807
func Fn1807(*base.Module, int32, int64, int64, int64, int64, int64, int64, int64)

//go:linkname Fn1812 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1812
func Fn1812(*base.Module, int32, int64, int64)

//go:linkname Fn1816 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn1816
func Fn1816(*base.Module, int32, int32)

//go:linkname Fn1820 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1820
func Fn1820(*base.Module, int32, int64, int64, int64) int32

//go:linkname Fn1821 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1821
func Fn1821(*base.Module, int32, int64, int64, int64, int64, int64, int64)

//go:linkname Fn1825 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1825
func Fn1825(*base.Module, int32)

//go:linkname Fn1831 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1831
func Fn1831(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn1839 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn1839
func Fn1839(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1855 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1855
func Fn1855(*base.Module, int64, int32) int32

//go:linkname Fn1858 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1858
func Fn1858(*base.Module, int32, int64, int32)

//go:linkname Fn1862 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1862
func Fn1862(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1904 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn1904
func Fn1904(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1959 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn1959
func Fn1959(*base.Module, int32, int32) int32

//go:linkname Fn2005 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2005
func Fn2005(*base.Module, int32, int32, int32)

//go:linkname Fn2006 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2006
func Fn2006(*base.Module, int32, int32)

//go:linkname Fn2008 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2008
func Fn2008(*base.Module, int32, int32, int32) int32

//go:linkname Fn2099 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2099
func Fn2099(*base.Module, int32, int32, int32)

//go:linkname Fn2116 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2116
func Fn2116(*base.Module, int32, int32, int32)

//go:linkname Fn2139 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2139
func Fn2139(*base.Module, int32, int32)

//go:linkname Fn2170 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2170
func Fn2170(*base.Module, int32, int32)

//go:linkname Fn2172 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2172
func Fn2172(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn2176 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2176
func Fn2176(*base.Module, int32, int32) int32

//go:linkname Fn2182 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2182
func Fn2182(*base.Module, int32) int32

//go:linkname Fn2183 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2183
func Fn2183(*base.Module, int32) int32

//go:linkname Fn2199 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2199
func Fn2199(*base.Module, int32, int32) int32

//go:linkname Fn2212 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2212
func Fn2212(*base.Module, int32, int32) int32

//go:linkname Fn2215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2215
func Fn2215(*base.Module, int32, int32)

//go:linkname Fn2218 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2218
func Fn2218(*base.Module, int32, int32)

//go:linkname Fn2220 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2220
func Fn2220(*base.Module, int32, int32, int32)

//go:linkname Fn2222 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2222
func Fn2222(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2223 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2223
func Fn2223(*base.Module, int32)

//go:linkname Fn2237 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn2237
func Fn2237(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2239 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2239
func Fn2239(*base.Module, int32)

//go:linkname Fn2244 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn2244
func Fn2244(*base.Module, int32, int32)

//go:linkname Fn2253 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2253
func Fn2253(*base.Module, int32)

//go:linkname Fn2263 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2263
func Fn2263(*base.Module, int32, int32)

//go:linkname Fn2265 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2265
func Fn2265(*base.Module, int32)

//go:linkname Fn2290 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2290
func Fn2290(*base.Module, int32, int32, int32)

//go:linkname Fn2294 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2294
func Fn2294(*base.Module, int32, int32)

//go:linkname Fn2305 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2305
func Fn2305(*base.Module, int32, int32)

//go:linkname Fn2360 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2360
func Fn2360(*base.Module, int64, int32) int64

//go:linkname Fn2397 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2397
func Fn2397(*base.Module, int32, int32) int32

//go:linkname Fn2411 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2411
func Fn2411(*base.Module, int32) int32

//go:linkname Fn2428 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2428
func Fn2428(*base.Module, int32)

//go:linkname Fn2430 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2430
func Fn2430(*base.Module, int32, int32) int32

//go:linkname Fn2436 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2436
func Fn2436(*base.Module, int32, int32)

//go:linkname Fn2438 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2438
func Fn2438(*base.Module, int32, int32)

//go:linkname Fn2441 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2441
func Fn2441(*base.Module, int32, int32)

//go:linkname Fn2465 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2465
func Fn2465(*base.Module, int32) int32

//go:linkname Fn2491 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2491
func Fn2491(*base.Module, int32) float64

//go:linkname Fn2494 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2494
func Fn2494(*base.Module, int32) float32

//go:linkname Fn2520 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2520
func Fn2520(*base.Module, int32, int32)

//go:linkname Fn2524 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2524
func Fn2524(*base.Module, int32)

//go:linkname Fn2525 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2525
func Fn2525(*base.Module, int32, int32)

//go:linkname Fn2526 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2526
func Fn2526(*base.Module, int32)

//go:linkname Fn2532 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2532
func Fn2532(*base.Module, int32, int32, int32)

//go:linkname Fn2533 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2533
func Fn2533(*base.Module, int32, int32, int32) int32

//go:linkname Fn2534 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2534
func Fn2534(*base.Module, int32, int32, int32)

//go:linkname Fn2545 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2545
func Fn2545(*base.Module, int32, int32) int32

//go:linkname Fn2550 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2550
func Fn2550(*base.Module, int32, int32)

//go:linkname Fn2554 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2554
func Fn2554(*base.Module, int32, int32) int64

//go:linkname Fn2556 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2556
func Fn2556(*base.Module, int32, int32, int32) int32

//go:linkname Fn2557 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2557
func Fn2557(*base.Module, int64, int64, int32, int32)

//go:linkname Fn2566 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2566
func Fn2566(*base.Module, int32, int32) int32

//go:linkname Fn2569 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2569
func Fn2569(*base.Module, int32, int32)

//go:linkname Fn2575 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2575
func Fn2575(*base.Module, int64, int64, int32, int32)

//go:linkname Fn2589 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2589
func Fn2589(*base.Module, int32, int32) int32

//go:linkname Fn2634 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2634
func Fn2634(*base.Module, int32, int32)

//go:linkname Fn2635 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2635
func Fn2635(*base.Module, int32)

//go:linkname Fn2636 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2636
func Fn2636(*base.Module, int32)

//go:linkname Fn2637 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2637
func Fn2637(*base.Module, int32, int32)

//go:linkname Fn2638 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2638
func Fn2638(*base.Module, int32, int32)

//go:linkname Fn2640 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2640
func Fn2640(*base.Module, int32)

//go:linkname Fn2690 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2690
func Fn2690(*base.Module, int32, int32)

//go:linkname Fn2691 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2691
func Fn2691(*base.Module, int32, int32)

//go:linkname Fn2694 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2694
func Fn2694(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2719 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2719
func Fn2719(*base.Module, int32, int32)

//go:linkname Fn2744 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2744
func Fn2744(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn2754 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2754
func Fn2754(*base.Module, int32)

//go:linkname Fn2755 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2755
func Fn2755(*base.Module, int32)

//go:linkname Fn2824 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2824
func Fn2824(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2853 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2853
func Fn2853(*base.Module, int32, int32)

//go:linkname Fn2856 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2856
func Fn2856(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2857 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2857
func Fn2857(*base.Module, int32)

//go:linkname Fn2871 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2871
func Fn2871(*base.Module, int32) int32

//go:linkname Fn2881 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn2881
func Fn2881(*base.Module, int32, int32)

//go:linkname Fn2904 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2904
func Fn2904(*base.Module, int32, int32)

//go:linkname Fn2906 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2906
func Fn2906(*base.Module, int32, int32)

//go:linkname Fn2916 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2916
func Fn2916(*base.Module, int32, int32) int32

//go:linkname Fn2923 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2923
func Fn2923(*base.Module, int32, int32)

//go:linkname Fn2927 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2927
func Fn2927(*base.Module, int32, int32)

//go:linkname Fn2936 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2936
func Fn2936(*base.Module, int32) int32

//go:linkname Fn2950 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2950
func Fn2950(*base.Module, int32, int32)

//go:linkname Fn2953 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2953
func Fn2953(*base.Module, int32) int32

//go:linkname Fn2958 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2958
func Fn2958(*base.Module, int32, int32) int32

//go:linkname Fn2959 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn2959
func Fn2959(*base.Module, int32, int32, int32)

//go:linkname Fn2969 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2969
func Fn2969(*base.Module, int32, int32, int32) int32

//go:linkname Fn2973 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2973
func Fn2973(*base.Module, int32, int32)

//go:linkname Fn2984 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn2984
func Fn2984(*base.Module, int32, int32, int32)

//go:linkname Fn3029 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3029
func Fn3029(*base.Module, int32, int32, int32) int32

//go:linkname Fn3043 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3043
func Fn3043(*base.Module, int32, int32, int32)

//go:linkname Fn3050 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3050
func Fn3050(*base.Module, int32, int32)

//go:linkname Fn3061 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3061
func Fn3061(*base.Module, int32, int32) int32

//go:linkname Fn3064 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3064
func Fn3064(*base.Module, int32)

//go:linkname Fn3072 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3072
func Fn3072(*base.Module, int32)

//go:linkname Fn3081 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3081
func Fn3081(*base.Module, int32)

//go:linkname Fn3090 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3090
func Fn3090(*base.Module, int32, int32)

//go:linkname Fn3133 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3133
func Fn3133(*base.Module, int32, int32)

//go:linkname Fn3175 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3175
func Fn3175(*base.Module) int32

//go:linkname Fn3176 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3176
func Fn3176(*base.Module, int32)

//go:linkname Fn3188 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3188
func Fn3188(*base.Module, int32) int32

//go:linkname Fn3189 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3189
func Fn3189(*base.Module, int32)

//go:linkname Fn3190 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3190
func Fn3190(*base.Module, int32, int32)

//go:linkname Fn3194 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3194
func Fn3194(*base.Module, int32, int32, int32) int32

//go:linkname Fn3205 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3205
func Fn3205(*base.Module, int32)

//go:linkname Fn3211 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3211
func Fn3211(*base.Module, int32, int32) int32

//go:linkname Fn3215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3215
func Fn3215(*base.Module, int32)

//go:linkname Fn3234 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3234
func Fn3234(*base.Module, int32)

//go:linkname Fn3237 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3237
func Fn3237(*base.Module, int32, int32)

//go:linkname Fn3245 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3245
func Fn3245(*base.Module, int32, int32) int32

//go:linkname Fn3248 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3248
func Fn3248(*base.Module, int32)

//go:linkname Fn3251 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3251
func Fn3251(*base.Module, int32)

//go:linkname Fn3253 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3253
func Fn3253(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3255 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3255
func Fn3255(*base.Module, int32, int32)

//go:linkname Fn3268 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3268
func Fn3268(*base.Module, int32)

//go:linkname Fn3288 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3288
func Fn3288(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3294 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3294
func Fn3294(*base.Module, int32, int32, int32) int32

//go:linkname Fn3307 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3307
func Fn3307(*base.Module, int32, int32, int32)

//go:linkname Fn3314 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3314
func Fn3314(*base.Module, int32, int32) int32

//go:linkname Fn3324 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3324
func Fn3324(*base.Module, int32, int32)

//go:linkname Fn3330 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3330
func Fn3330(*base.Module, int32, int32, int32)

//go:linkname Fn3331 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3331
func Fn3331(*base.Module, int32)

//go:linkname Fn3338 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3338
func Fn3338(*base.Module, int32)

//go:linkname Fn3345 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3345
func Fn3345(*base.Module, int32, int32, int32) int32

//go:linkname Fn3347 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3347
func Fn3347(*base.Module, int32)

//go:linkname Fn3352 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3352
func Fn3352(*base.Module, int32)

//go:linkname Fn3353 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3353
func Fn3353(*base.Module, int32)

//go:linkname Fn3354 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3354
func Fn3354(*base.Module, int32)

//go:linkname Fn3356 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3356
func Fn3356(*base.Module, int32, int32) int32

//go:linkname Fn3375 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3375
func Fn3375(*base.Module, int32, int32)

//go:linkname Fn3379 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3379
func Fn3379(*base.Module, int32, int32, int32)

//go:linkname Fn3395 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3395
func Fn3395(*base.Module, int32, int32, int32)

//go:linkname Fn3396 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3396
func Fn3396(*base.Module, int32, int32)

//go:linkname Fn3398 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3398
func Fn3398(*base.Module, int32)

//go:linkname Fn3402 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3402
func Fn3402(*base.Module, int32, int32)

//go:linkname Fn3415 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3416 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3416
func Fn3416(*base.Module, int32)

//go:linkname Fn3417 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3417
func Fn3417(*base.Module, int32, int32, int32)

//go:linkname Fn3421 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3421
func Fn3421(*base.Module, int32, int32)

//go:linkname Fn3464 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3464
func Fn3464(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3475 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3475
func Fn3475(*base.Module, int32, int32, int32)

//go:linkname Fn3513 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3513
func Fn3513(*base.Module, int32, int32)

//go:linkname Fn3521 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3521
func Fn3521(*base.Module, int32) int32

//go:linkname Fn3539 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3539
func Fn3539(*base.Module, int32, int32)

//go:linkname Fn3546 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3546
func Fn3546(*base.Module, int32) int32

//go:linkname Fn3547 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3547
func Fn3547(*base.Module, int32) int32

//go:linkname Fn3550 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3550
func Fn3550(*base.Module, int32, int32)

//go:linkname Fn3555 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3555
func Fn3555(*base.Module, int32)

//go:linkname Fn3562 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3562
func Fn3562(*base.Module, int32)

//go:linkname Fn3568 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3568
func Fn3568(*base.Module, int32, int32)

//go:linkname Fn3585 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn3585
func Fn3585(*base.Module, int32) int32

//go:linkname Fn3600 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3600
func Fn3600(*base.Module, int32)

//go:linkname Fn3612 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3612
func Fn3612(*base.Module, int32)

//go:linkname Fn3613 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3613
func Fn3613(*base.Module, int32)

//go:linkname Fn3614 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3614
func Fn3614(*base.Module, int32)

//go:linkname Fn3615 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3615
func Fn3615(*base.Module, int32)

//go:linkname Fn3616 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3616
func Fn3616(*base.Module, int32)

//go:linkname Fn3617 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3617
func Fn3617(*base.Module, int32) int32

//go:linkname Fn3622 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3622
func Fn3622(*base.Module, int32)

//go:linkname Fn3623 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3623
func Fn3623(*base.Module, int32, int32, int32)

//go:linkname Fn3624 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn3624
func Fn3624(*base.Module, int32)

//go:linkname Fn3639 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3639
func Fn3639(*base.Module, int32, int32) int32

//go:linkname Fn3648 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3648
func Fn3648(*base.Module, int32, int32)

//go:linkname Fn3674 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3674
func Fn3674(*base.Module, int32, int32)

//go:linkname Fn3679 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3679
func Fn3679(*base.Module, int32, int32) int32

//go:linkname Fn3688 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3688
func Fn3688(*base.Module, int32, int32)

//go:linkname Fn3703 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3703
func Fn3703(*base.Module, int32, int32)

//go:linkname Fn3707 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3707
func Fn3707(*base.Module, int32, int32)

//go:linkname Fn3712 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3712
func Fn3712(*base.Module, int32) int32

//go:linkname Fn3726 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3726
func Fn3726(*base.Module, int32, int32)

//go:linkname Fn3739 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3739
func Fn3739(*base.Module, int32) int32

//go:linkname Fn3748 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn3748
func Fn3748(*base.Module, int32, int32)

//go:linkname Fn3768 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3768
func Fn3768(*base.Module, int32)

//go:linkname Fn3770 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3770
func Fn3770(*base.Module, int32, int32, int32)

//go:linkname Fn3771 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3771
func Fn3771(*base.Module, int32)

//go:linkname Fn3810 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn3810
func Fn3810(*base.Module, int32, int32)

//go:linkname Fn3811 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3811
func Fn3811(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3816 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3816
func Fn3816(*base.Module, int32, int32) int32

//go:linkname Fn3835 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn3835
func Fn3835(*base.Module, int32, int32, int32) int32

//go:linkname Fn3838 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3838
func Fn3838(*base.Module, int32)

//go:linkname Fn3839 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3839
func Fn3839(*base.Module, int32)

//go:linkname Fn3840 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3840
func Fn3840(*base.Module, int32) int32

//go:linkname Fn3841 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3841
func Fn3841(*base.Module, int32) int32

//go:linkname Fn3843 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3843
func Fn3843(*base.Module, int32, int32) int32

//go:linkname Fn3856 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3856
func Fn3856(*base.Module, int32, int32, int32)

//go:linkname Fn3871 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3871
func Fn3871(*base.Module, int32) int32

//go:linkname Fn3917 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3917
func Fn3917(*base.Module, int32, int32) int32

//go:linkname Fn3943 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3943
func Fn3943(*base.Module, int32) int32

//go:linkname Fn3965 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3965
func Fn3965(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3983 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3983
func Fn3983(*base.Module, int32, int32)

//go:linkname Fn3985 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3985
func Fn3985(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3989 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn3989
func Fn3989(*base.Module, int32, int32, int32) int32

//go:linkname Fn3995 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn3995
func Fn3995(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4009 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4009
func Fn4009(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4010 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4010
func Fn4010(*base.Module, int32, int32) int32

//go:linkname Fn4054 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4054
func Fn4054(*base.Module, int32, int32) int32

//go:linkname Fn4057 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4057
func Fn4057(*base.Module, int32, int32, int32)

//go:linkname Fn4058 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4058
func Fn4058(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4063 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4063
func Fn4063(*base.Module, int32) int32

//go:linkname Fn4068 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4068
func Fn4068(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4075 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4075
func Fn4075(*base.Module, int32, int32) int32

//go:linkname Fn4076 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4076
func Fn4076(*base.Module, int32) int32

//go:linkname Fn4081 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4081
func Fn4081(*base.Module, int32, int32, int32)

//go:linkname Fn4085 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4085
func Fn4085(*base.Module, int32, int32, int32)

//go:linkname Fn4091 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4091
func Fn4091(*base.Module, int32) int32

//go:linkname Fn4120 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4120
func Fn4120(*base.Module, int64, int32, int32) int64

//go:linkname Fn4131 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4131
func Fn4131(*base.Module, int32, int32) int32

//go:linkname Fn4132 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4132
func Fn4132(*base.Module, int32) int32

//go:linkname Fn4135 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4135
func Fn4135(*base.Module, int32, int32)

//go:linkname Fn4137 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4137
func Fn4137(*base.Module, int32)

//go:linkname Fn4140 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4140
func Fn4140(*base.Module, int32) int32

//go:linkname Fn4154 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4154
func Fn4154(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4199 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4199
func Fn4199(*base.Module, int32) int32

//go:linkname Fn4241 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4241
func Fn4241(*base.Module, int32)

//go:linkname Fn4246 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4246
func Fn4246(*base.Module, int32, int32, int32)

//go:linkname Fn4252 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4252
func Fn4252(*base.Module, int32, int32) int32

//go:linkname Fn4253 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4253
func Fn4253(*base.Module, int32, int32) int32

//go:linkname Fn4254 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4254
func Fn4254(*base.Module, int32, int32) int32

//go:linkname Fn4262 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4262
func Fn4262(*base.Module, int32) int32

//go:linkname Fn4263 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn4263
func Fn4263(*base.Module, int32) int32

//go:linkname Fn4291 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4291
func Fn4291(*base.Module, int32) int32

//go:linkname Fn4303 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4303
func Fn4303(*base.Module, int32) int32

//go:linkname Fn4304 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4304
func Fn4304(*base.Module, int32) int32

//go:linkname Fn4306 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4306
func Fn4306(*base.Module, int32) int32

//go:linkname Fn4307 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4307
func Fn4307(*base.Module, int32) int32

//go:linkname Fn4316 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4316
func Fn4316(*base.Module, int32) int32

//go:linkname Fn4331 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4331
func Fn4331(*base.Module, int32, int32, int32) int32

//go:linkname Fn4333 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4333
func Fn4333(*base.Module, int32) int32

//go:linkname Fn4338 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4338
func Fn4338(*base.Module, int32, int32)

//go:linkname Fn4342 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4342
func Fn4342(*base.Module, int32) int32

//go:linkname Fn4346 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4346
func Fn4346(*base.Module, int32, int32, int32)

//go:linkname Fn4348 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4348
func Fn4348(*base.Module, int32) int32

//go:linkname Fn4356 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4356
func Fn4356(*base.Module, int32) int32

//go:linkname Fn4381 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4381
func Fn4381(*base.Module, int32)

//go:linkname Fn4418 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4418
func Fn4418(*base.Module, int32)

//go:linkname Fn4420 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4420
func Fn4420(*base.Module, int32) int32

//go:linkname Fn4444 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4444
func Fn4444(*base.Module, int32)

//go:linkname Fn4470 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4470
func Fn4470(*base.Module, int32, int32)

//go:linkname Fn4475 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4475
func Fn4475(*base.Module, int32)

//go:linkname Fn4482 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4482
func Fn4482(*base.Module, int32)

//go:linkname Fn4499 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4499
func Fn4499(*base.Module, int32, int32)

//go:linkname Fn4541 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn4541
func Fn4541(*base.Module, int32) int32

//go:linkname Fn4606 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4606
func Fn4606(*base.Module, int32)

//go:linkname Fn4681 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4681
func Fn4681(*base.Module, int32)

//go:linkname Fn4688 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4688
func Fn4688(*base.Module, int32)

//go:linkname Fn4772 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4772
func Fn4772(*base.Module, int32)

//go:linkname Fn4796 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4796
func Fn4796(*base.Module, int32, int32, int32)

//go:linkname Fn4803 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4803
func Fn4803(*base.Module, int32)

//go:linkname Fn4810 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn4810
func Fn4810(*base.Module, int32, int32, int32)

//go:linkname Fn4839 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn4839
func Fn4839(*base.Module, int32, int32)

//go:linkname Fn4879 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4879
func Fn4879(*base.Module, int32, int32)

//go:linkname Fn4882 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4882
func Fn4882(*base.Module, int32, int32)

//go:linkname Fn4883 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4883
func Fn4883(*base.Module, int32, int32)

//go:linkname Fn4884 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn4884
func Fn4884(*base.Module, int32, int32)

//go:linkname Fn4949 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4949
func Fn4949(*base.Module, int32, int32)

//go:linkname Fn4972 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4972
func Fn4972(*base.Module, int32)

//go:linkname Fn4975 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn4975
func Fn4975(*base.Module, int32)

//go:linkname Fn5025 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5025
func Fn5025(*base.Module, int32)

//go:linkname Fn5027 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5027
func Fn5027(*base.Module, int32)

//go:linkname Fn5030 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5030
func Fn5030(*base.Module, int64, int32, int32) int64

//go:linkname Fn5037 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5037
func Fn5037(*base.Module, int32, int32)

//go:linkname Fn5038 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5038
func Fn5038(*base.Module, int32, int32) int32

//go:linkname Fn5053 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5053
func Fn5053(*base.Module, int32, int32, int32) int32

//go:linkname Fn5183 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5183
func Fn5183(*base.Module, int32) int32

//go:linkname Fn5273 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5273
func Fn5273(*base.Module, int32) int32

//go:linkname Fn5291 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5291
func Fn5291(*base.Module, int32)

//go:linkname Fn5321 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5321
func Fn5321(*base.Module, int32, int32)

//go:linkname Fn5323 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5323
func Fn5323(*base.Module, int32, int32)

//go:linkname Fn5326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5326
func Fn5326(*base.Module, int32, int32, int32) int32

//go:linkname Fn5331 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5331
func Fn5331(*base.Module, int32, int32) int32

//go:linkname Fn5361 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5361
func Fn5361(*base.Module, int32)

//go:linkname Fn5369 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5369
func Fn5369(*base.Module, int32, int32) int32

//go:linkname Fn5370 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5370
func Fn5370(*base.Module, int32)

//go:linkname Fn5372 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5372
func Fn5372(*base.Module, int32)

//go:linkname Fn5373 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5373
func Fn5373(*base.Module, int32)

//go:linkname Fn5397 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5397
func Fn5397(*base.Module, int32, int32)

//go:linkname Fn5402 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5402
func Fn5402(*base.Module, int32, int32) int32

//go:linkname Fn5451 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn5451
func Fn5451(*base.Module, int32, int32)

//go:linkname Fn5460 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5460
func Fn5460(*base.Module, int32, int32, int32)

//go:linkname Fn5463 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5463
func Fn5463(*base.Module, int32)

//go:linkname Fn5481 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5481
func Fn5481(*base.Module, int32) int32

//go:linkname Fn5482 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5482
func Fn5482(*base.Module, int32, int32) int32

//go:linkname Fn5483 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5483
func Fn5483(*base.Module, int32, int32) int32

//go:linkname Fn5485 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5485
func Fn5485(*base.Module, int32, int32, int32) int32

//go:linkname Fn5486 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5486
func Fn5486(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5551 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5551
func Fn5551(*base.Module, int32)

//go:linkname Fn5558 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5558
func Fn5558(*base.Module, int32)

//go:linkname Fn5561 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5561
func Fn5561(*base.Module, int32)

//go:linkname Fn5574 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5574
func Fn5574(*base.Module, int32) int32

//go:linkname Fn5576 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5576
func Fn5576(*base.Module, int32, int32, int32)

//go:linkname Fn5579 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5579
func Fn5579(*base.Module, int32, int32)

//go:linkname Fn5580 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn5580
func Fn5580(*base.Module, int32, int32)

//go:linkname Fn5686 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5686
func Fn5686(*base.Module, int32)

//go:linkname Fn5689 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5689
func Fn5689(*base.Module, int32, int32) int32

//go:linkname Fn5703 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5703
func Fn5703(*base.Module, int32) int32

//go:linkname Fn5709 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn5709
func Fn5709(*base.Module, int32) int32

//go:linkname Fn5718 github.com/tyzerrr/spanneranalyzerwasm2go/p3.Fn5718
func Fn5718(*base.Module, int32, int32, int32) int32

//go:linkname Fn5780 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5780
func Fn5780(*base.Module, int32, int32) int32

//go:linkname Fn5803 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5803
func Fn5803(*base.Module, int32)

//go:linkname Fn5840 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5840
func Fn5840(*base.Module, int32, int32, int32)

//go:linkname Fn5842 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5842
func Fn5842(*base.Module, int32, int32) int32

//go:linkname Fn5859 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5859
func Fn5859(*base.Module, int32, int32)

//go:linkname Fn5862 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn5862
func Fn5862(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5867 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5867
func Fn5867(*base.Module, int32, int32) int32

//go:linkname Fn5879 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5879
func Fn5879(*base.Module) int32

//go:linkname Fn5881 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5881
func Fn5881(*base.Module) int32

//go:linkname Fn5889 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5889
func Fn5889(*base.Module, int32, int32) int32

//go:linkname Fn5897 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5897
func Fn5897(*base.Module, int32, int32, int32)

//go:linkname Fn5899 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn5899
func Fn5899(*base.Module, int32, int32, int32) int32

//go:linkname Fn5909 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5909
func Fn5909(*base.Module, int32)

//go:linkname Fn5912 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn5912
func Fn5912(*base.Module, int32, int32)

//go:linkname Fn5937 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5937
func Fn5937(*base.Module, int32) int32

//go:linkname Fn5968 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn5968
func Fn5968(*base.Module, int32) int32

//go:linkname Fn6003 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6003
func Fn6003(*base.Module, int32, int32) int32

//go:linkname Fn6025 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6025
func Fn6025(*base.Module, int32) int32

//go:linkname Fn6033 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6033
func Fn6033(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6038 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn6038
func Fn6038(*base.Module, int32, int32, int32) int32

//go:linkname Fn6039 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6039
func Fn6039(*base.Module, int32)

//go:linkname Fn6043 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6043
func Fn6043(*base.Module, int32, int32) int32

//go:linkname Fn6044 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6044
func Fn6044(*base.Module, int32, int32) int32

//go:linkname Fn6045 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn6045
func Fn6045(*base.Module, int32)

//go:linkname Fn6051 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6051
func Fn6051(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6067 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6067
func Fn6067(*base.Module, int32, int32)

//go:linkname Fn6126 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6126
func Fn6126(*base.Module, int32)

//go:linkname Fn6149 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6149
func Fn6149(*base.Module, int32, int32)

//go:linkname Fn6241 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6241
func Fn6241(*base.Module, int32, int32, int32)

//go:linkname Fn6282 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn6282
func Fn6282(*base.Module, int32, int32, int32)

//go:linkname Fn6293 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6293
func Fn6293(*base.Module, int32)

//go:linkname Fn6324 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6324
func Fn6324(*base.Module, int32, int32)

//go:linkname Fn6361 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6361
func Fn6361(*base.Module, int32, int32, int32)

//go:linkname Fn6410 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6410
func Fn6410(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6458 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6458
func Fn6458(*base.Module, int32, int32)

//go:linkname Fn6470 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6470
func Fn6470(*base.Module, int32, int32)

//go:linkname Fn6472 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6472
func Fn6472(*base.Module, int32)

//go:linkname Fn6476 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn6476
func Fn6476(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6477 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6477
func Fn6477(*base.Module, int32) int32

//go:linkname Fn6482 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6482
func Fn6482(*base.Module, int32, int32)

//go:linkname Fn6489 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6489
func Fn6489(*base.Module, int32, int32) int32

//go:linkname Fn6526 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6526
func Fn6526(*base.Module, int32, int32)

//go:linkname Fn6527 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6527
func Fn6527(*base.Module, int32, int32)

//go:linkname Fn6530 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6530
func Fn6530(*base.Module, int32)

//go:linkname Fn6536 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6536
func Fn6536(*base.Module, int32)

//go:linkname Fn6540 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6540
func Fn6540(*base.Module, int32)

//go:linkname Fn6553 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6553
func Fn6553(*base.Module, int32)

//go:linkname Fn6554 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6554
func Fn6554(*base.Module, int32, int32)

//go:linkname Fn6562 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6562
func Fn6562(*base.Module, int32, int32, int32)

//go:linkname Fn6609 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6609
func Fn6609(*base.Module, int32, int32, int32)

//go:linkname Fn6611 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6611
func Fn6611(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6615 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6615
func Fn6615(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6620 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6620
func Fn6620(*base.Module, int32, int32, int64) int32

//go:linkname Fn6643 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6643
func Fn6643(*base.Module, int32, int32, int32) int32

//go:linkname Fn6653 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6653
func Fn6653(*base.Module, int32, int32, int32)

//go:linkname Fn6674 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6674
func Fn6674(*base.Module, int32, int32, int32)

//go:linkname Fn6675 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6675
func Fn6675(*base.Module, int32, int32, int32)

//go:linkname Fn6685 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6685
func Fn6685(*base.Module, int32, int32) int32

//go:linkname Fn6753 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6753
func Fn6753(*base.Module, int32, int32)

//go:linkname Fn6763 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6763
func Fn6763(*base.Module, int32, int32)

//go:linkname Fn6764 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6764
func Fn6764(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6765 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6765
func Fn6765(*base.Module, int32, int32)

//go:linkname Fn6838 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6838
func Fn6838(*base.Module, int32, int32, int32)

//go:linkname Fn6852 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6852
func Fn6852(*base.Module, int32, int32)

//go:linkname Fn6860 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn6860
func Fn6860(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6864 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6864
func Fn6864(*base.Module, int32, int32, int32)

//go:linkname Fn6896 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6896
func Fn6896(*base.Module, int32, int32)

//go:linkname Fn6912 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6912
func Fn6912(*base.Module, int32) int32

//go:linkname Fn6919 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6919
func Fn6919(*base.Module, int32, int32, int32)

//go:linkname Fn6920 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn6920
func Fn6920(*base.Module, int32, int32, int32)

//go:linkname Fn6922 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6922
func Fn6922(*base.Module, int64, int64, int32, int32)

//go:linkname Fn6923 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6923
func Fn6923(*base.Module, int64, int64, int32, int32)

//go:linkname Fn6924 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6924
func Fn6924(*base.Module, int64, int64, int32, int32)

//go:linkname Fn6928 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6928
func Fn6928(*base.Module, int32, int32, int32)

//go:linkname Fn6934 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn6934
func Fn6934(*base.Module, int32, int64)

//go:linkname Fn6975 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn6975
func Fn6975(*base.Module, int32)

//go:linkname Fn7004 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7004
func Fn7004(*base.Module, int32) int32

//go:linkname Fn7006 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7006
func Fn7006(*base.Module, int32, int32)

//go:linkname Fn7009 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7009
func Fn7009(*base.Module, int32)

//go:linkname Fn7024 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7024
func Fn7024(*base.Module, int32) int32

//go:linkname Fn7042 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7042
func Fn7042(*base.Module, int32, int32) int32

//go:linkname Fn7048 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7048
func Fn7048(*base.Module, int32) int32

//go:linkname Fn7073 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn7073
func Fn7073(*base.Module, int32) int32

//go:linkname Fn7089 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7089
func Fn7089(*base.Module, int32, int32)

//go:linkname Fn7091 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7091
func Fn7091(*base.Module, int32)

//go:linkname Fn7093 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7093
func Fn7093(*base.Module, int32) int32

//go:linkname Fn7095 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7095
func Fn7095(*base.Module, int32) int32

//go:linkname Fn7101 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7101
func Fn7101(*base.Module, int32) int32

//go:linkname Fn7110 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7110
func Fn7110(*base.Module, int32)

//go:linkname Fn7134 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7134
func Fn7134(*base.Module, int32, int32, int32) int32

//go:linkname Fn7136 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7136
func Fn7136(*base.Module, int32) int32

//go:linkname Fn7149 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7149
func Fn7149(*base.Module, int32) int32

//go:linkname Fn7150 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7150
func Fn7150(*base.Module, int32)

//go:linkname Fn7168 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7168
func Fn7168(*base.Module, int32)

//go:linkname Fn7169 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7169
func Fn7169(*base.Module, int32, int32, int32) int32

//go:linkname Fn7182 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7182
func Fn7182(*base.Module, int32)

//go:linkname Fn7184 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7184
func Fn7184(*base.Module, int32, int32) int32

//go:linkname Fn7261 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn7261
func Fn7261(*base.Module, int32)

//go:linkname Fn7274 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7274
func Fn7274(*base.Module, int32)

//go:linkname Fn7293 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7293
func Fn7293(*base.Module, int32)

//go:linkname Fn7311 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7311
func Fn7311(*base.Module, int32)

//go:linkname Fn7323 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7323
func Fn7323(*base.Module, int32) int32

//go:linkname Fn7376 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7376
func Fn7376(*base.Module, int32)

//go:linkname Fn7429 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7429
func Fn7429(*base.Module, int32)

//go:linkname Fn7460 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7460
func Fn7460(*base.Module, int32) int32

//go:linkname Fn7461 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7461
func Fn7461(*base.Module, int32) int32

//go:linkname Fn7489 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7489
func Fn7489(*base.Module, int32) int32

//go:linkname Fn7491 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn7491
func Fn7491(*base.Module, int32) int32

//go:linkname Fn7499 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7499
func Fn7499(*base.Module, int32)

//go:linkname Fn7555 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7555
func Fn7555(*base.Module, int32) int32

//go:linkname Fn7563 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn7563
func Fn7563(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7578 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn7578
func Fn7578(*base.Module, int32, int32)

//go:linkname Fn7599 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7599
func Fn7599(*base.Module, int32, int32) int32

//go:linkname Fn7604 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7604
func Fn7604(*base.Module, int32, int32)

//go:linkname Fn7617 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7617
func Fn7617(*base.Module, int32)

//go:linkname Fn7628 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7628
func Fn7628(*base.Module, int32, int32)

//go:linkname Fn7637 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn7637
func Fn7637(*base.Module, int32) int32

//go:linkname Fn9248 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn9248
func Fn9248(*base.Module, int32, int32)

//go:linkname Fn9312 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn9312
func Fn9312(*base.Module, int32, int32)

//go:linkname Fn9409 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9409
func Fn9409(*base.Module, int32, int32, int32)

//go:linkname Fn9413 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9413
func Fn9413(*base.Module, int32, int32, int32)

//go:linkname Fn9414 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9414
func Fn9414(*base.Module, int32, int32)

//go:linkname Fn9440 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9440
func Fn9440(*base.Module, int32, int32, int32)

//go:linkname Fn9470 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9470
func Fn9470(*base.Module, int32, int32)

//go:linkname Fn9842 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9842
func Fn9842(*base.Module, int32, int32, int32)

//go:linkname Fn9847 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9847
func Fn9847(*base.Module, int32, int32, int32)

//go:linkname Fn9850 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9850
func Fn9850(*base.Module, int32, int32, int32) int32

//go:linkname Fn9868 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn9868
func Fn9868(*base.Module, int32, int32, int32) int32

//go:linkname Fn9873 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9873
func Fn9873(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn9875 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9875
func Fn9875(*base.Module, int32)

//go:linkname Fn9997 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn9997
func Fn9997(*base.Module, int32) int32

//go:linkname Fn9999 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn9999
func Fn9999(*base.Module, int32)

//go:linkname Fn10000 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10000
func Fn10000(*base.Module, int32)

//go:linkname Fn10001 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10001
func Fn10001(*base.Module, int32)

//go:linkname Fn10023 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10023
func Fn10023(*base.Module, int32, int32, int32)

//go:linkname Fn10036 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10036
func Fn10036(*base.Module, int32, int32, int32)

//go:linkname Fn10053 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10053
func Fn10053(*base.Module, int32)

//go:linkname Fn10054 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10054
func Fn10054(*base.Module, int32)

//go:linkname Fn10106 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10106
func Fn10106(*base.Module, int32)

//go:linkname Fn10127 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10127
func Fn10127(*base.Module, int32, int32)

//go:linkname Fn10140 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10140
func Fn10140(*base.Module, int32, int32)

//go:linkname Fn10141 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10141
func Fn10141(*base.Module, int32, int32, int32)

//go:linkname Fn10160 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10160
func Fn10160(*base.Module, int32) int32

//go:linkname Fn10188 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10188
func Fn10188(*base.Module, int64, int32, int32)

//go:linkname Fn10191 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10191
func Fn10191(*base.Module, int32, int32)

//go:linkname Fn10223 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10223
func Fn10223(*base.Module, int32, int32) int32

//go:linkname Fn10247 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10247
func Fn10247(*base.Module, int32)

//go:linkname Fn10260 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10260
func Fn10260(*base.Module, int32, int32, int32) int32

//go:linkname Fn10262 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10262
func Fn10262(*base.Module, int32, int32) int32

//go:linkname Fn10266 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10266
func Fn10266(*base.Module, int32) int32

//go:linkname Fn10267 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10267
func Fn10267(*base.Module, int32)

//go:linkname Fn10269 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10269
func Fn10269(*base.Module, int32) int32

//go:linkname Fn10276 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10276
func Fn10276(*base.Module, int32) int32

//go:linkname Fn10301 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn10301
func Fn10301(*base.Module, int32, int32) int32

//go:linkname Fn10311 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10311
func Fn10311(*base.Module, int32) int32

//go:linkname Fn10315 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10315
func Fn10315(*base.Module, int32, int32, int32) int32

//go:linkname Fn10316 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10316
func Fn10316(*base.Module, int32, int32, int32) int32

//go:linkname Fn10317 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10317
func Fn10317(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10322 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10322
func Fn10322(*base.Module, int32, int32)

//go:linkname Fn10326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10326
func Fn10326(*base.Module, int32, int32) int32

//go:linkname Fn10330 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10330
func Fn10330(*base.Module, int32) int32

//go:linkname Fn10338 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10338
func Fn10338(*base.Module, int32, int32, int32) int32

//go:linkname Fn10339 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10339
func Fn10339(*base.Module, int32, int32, int32)

//go:linkname Fn10350 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10350
func Fn10350(*base.Module, int32)

//go:linkname Fn10352 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10352
func Fn10352(*base.Module, int32) int32

//go:linkname Fn10372 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn10372
func Fn10372(*base.Module, int32) int32

//go:linkname Fn10400 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10400
func Fn10400(*base.Module, int32) int32

//go:linkname Fn10406 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10406
func Fn10406(*base.Module, int32) int32

//go:linkname Fn10517 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn10517
func Fn10517(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10555 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10555
func Fn10555(*base.Module, int32, int32)

//go:linkname Fn10624 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10624
func Fn10624(*base.Module, int32)

//go:linkname Fn10645 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10645
func Fn10645(*base.Module, int32)

//go:linkname Fn10652 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10652
func Fn10652(*base.Module, int32) int32

//go:linkname Fn10660 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10660
func Fn10660(*base.Module, int32)

//go:linkname Fn10661 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn10661
func Fn10661(*base.Module, int32)

//go:linkname Fn10665 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10665
func Fn10665(*base.Module, int32, int32)

//go:linkname Fn10672 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10672
func Fn10672(*base.Module, int32) int32

//go:linkname Fn10675 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10675
func Fn10675(*base.Module, int64, int32) int64

//go:linkname Fn10676 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10676
func Fn10676(*base.Module, int32, int32)

//go:linkname Fn10704 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10704
func Fn10704(*base.Module, int32, int32)

//go:linkname Fn10795 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10795
func Fn10795(*base.Module, int32) int32

//go:linkname Fn10798 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10798
func Fn10798(*base.Module, int32)

//go:linkname Fn10804 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10804
func Fn10804(*base.Module, int32, int32) int32

//go:linkname Fn10809 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10809
func Fn10809(*base.Module, int32, int32) int32

//go:linkname Fn10810 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10810
func Fn10810(*base.Module, int32, int32) int32

//go:linkname Fn10812 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10812
func Fn10812(*base.Module, int32) int32

//go:linkname Fn10819 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10819
func Fn10819(*base.Module, int32, int32)

//go:linkname Fn10827 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10827
func Fn10827(*base.Module, int32)

//go:linkname Fn10828 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn10828
func Fn10828(*base.Module, int32)

//go:linkname Fn10849 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10849
func Fn10849(*base.Module, int32, int32)

//go:linkname Fn10852 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10852
func Fn10852(*base.Module, int32) int32

//go:linkname Fn10900 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10900
func Fn10900(*base.Module, int32) int32

//go:linkname Fn10915 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10915
func Fn10915(*base.Module, int32) int32

//go:linkname Fn10926 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn10926
func Fn10926(*base.Module, int32) int32

//go:linkname Fn10929 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10929
func Fn10929(*base.Module, int32) int32

//go:linkname Fn10950 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10950
func Fn10950(*base.Module, int32) int32

//go:linkname Fn10951 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10951
func Fn10951(*base.Module, int32) int32

//go:linkname Fn10958 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn10958
func Fn10958(*base.Module, int32) int32

//go:linkname Fn11010 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11010
func Fn11010(*base.Module, int32, int32) int32

//go:linkname Fn11106 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11106
func Fn11106(*base.Module, int32)

//go:linkname Fn11139 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11139
func Fn11139(*base.Module, int32)

//go:linkname Fn11148 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11148
func Fn11148(*base.Module, int32)

//go:linkname Fn11151 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11151
func Fn11151(*base.Module, int32)

//go:linkname Fn11158 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11158
func Fn11158(*base.Module, int32)

//go:linkname Fn11220 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11220
func Fn11220(*base.Module, int32) int32

//go:linkname Fn11222 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11222
func Fn11222(*base.Module, int32, int32)

//go:linkname Fn11226 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11226
func Fn11226(*base.Module, int32) int32

//go:linkname Fn11255 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11255
func Fn11255(*base.Module, int32) int32

//go:linkname Fn11281 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11281
func Fn11281(*base.Module, int32, int32) int32

//go:linkname Fn11285 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11285
func Fn11285(*base.Module, int32, int32, int32)

//go:linkname Fn11291 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11291
func Fn11291(*base.Module, int32, int32) int32

//go:linkname Fn11296 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11296
func Fn11296(*base.Module, int32, int32, int32) int32

//go:linkname Fn11301 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11301
func Fn11301(*base.Module, int32, int32, int32) int32

//go:linkname Fn11303 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11303
func Fn11303(*base.Module, int32, int32, int32) int32

//go:linkname Fn11305 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11305
func Fn11305(*base.Module, int32, int32, int32) int32

//go:linkname Fn11310 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11310
func Fn11310(*base.Module, int32, int32, int32) int32

//go:linkname Fn11311 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11311
func Fn11311(*base.Module, int32, int32, int32)

//go:linkname Fn11312 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11312
func Fn11312(*base.Module, int32, int32, int32) int32

//go:linkname Fn11318 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11318
func Fn11318(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11322 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11322
func Fn11322(*base.Module, int32, int32)

//go:linkname Fn11330 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11330
func Fn11330(*base.Module, int32, int32, int32) int32

//go:linkname Fn11333 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11333
func Fn11333(*base.Module, int32)

//go:linkname Fn11334 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11334
func Fn11334(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11336 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11336
func Fn11336(*base.Module, int32, int32, int32)

//go:linkname Fn11338 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn11338
func Fn11338(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11388 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11388
func Fn11388(*base.Module, int32, int32, int32) int32

//go:linkname Fn11397 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11397
func Fn11397(*base.Module, int32, int32)

//go:linkname Fn11410 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11410
func Fn11410(*base.Module, int32, int32, int32) int32

//go:linkname Fn11428 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11428
func Fn11428(*base.Module, int32, int32, int32) int32

//go:linkname Fn11436 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11436
func Fn11436(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11437 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11437
func Fn11437(*base.Module, int32, int32) int32

//go:linkname Fn11463 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11463
func Fn11463(*base.Module, int32)

//go:linkname Fn11466 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11466
func Fn11466(*base.Module, int32)

//go:linkname Fn11488 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11488
func Fn11488(*base.Module, int32, int32, int32)

//go:linkname Fn11489 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11489
func Fn11489(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11494 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11494
func Fn11494(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11518 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11518
func Fn11518(*base.Module, int32) int32

//go:linkname Fn11538 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11538
func Fn11538(*base.Module, int32)

//go:linkname Fn11546 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11546
func Fn11546(*base.Module, int32) int32

//go:linkname Fn11554 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11554
func Fn11554(*base.Module, int32) int32

//go:linkname Fn11556 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11556
func Fn11556(*base.Module, int32, int32)

//go:linkname Fn11559 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11559
func Fn11559(*base.Module, int32, int32, int32) int32

//go:linkname Fn11560 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11560
func Fn11560(*base.Module, int32, int32, int32) int32

//go:linkname Fn11561 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11561
func Fn11561(*base.Module, int32, int32, int32)

//go:linkname Fn11565 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11565
func Fn11565(*base.Module, int32) int32

//go:linkname Fn11566 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11566
func Fn11566(*base.Module, int32, int32) int32

//go:linkname Fn11567 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11567
func Fn11567(*base.Module, int32) int32

//go:linkname Fn11573 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn11573
func Fn11573(*base.Module, int32)

//go:linkname Fn11577 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11577
func Fn11577(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11579 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11579
func Fn11579(*base.Module, int32, int32)

//go:linkname Fn11580 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11580
func Fn11580(*base.Module, int32, int32, int32)

//go:linkname Fn11581 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11581
func Fn11581(*base.Module, int32, int32) int32

//go:linkname Fn11583 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11583
func Fn11583(*base.Module, int32) int32

//go:linkname Fn11585 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11585
func Fn11585(*base.Module, int64, int32, int32) int64

//go:linkname Fn11589 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11589
func Fn11589(*base.Module, int32) int32

//go:linkname Fn11593 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11593
func Fn11593(*base.Module, int32, int32)

//go:linkname Fn11594 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11594
func Fn11594(*base.Module, int32, int32)

//go:linkname Fn11597 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11597
func Fn11597(*base.Module, int32, int32)

//go:linkname Fn11599 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11599
func Fn11599(*base.Module, int32, int32)

//go:linkname Fn11601 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn11601
func Fn11601(*base.Module, int32) int32

//go:linkname Fn11602 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11602
func Fn11602(*base.Module, int32, int32, int32) int32

//go:linkname Fn11620 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11620
func Fn11620(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11689 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11689
func Fn11689(*base.Module, int32, int32)

//go:linkname Fn11690 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11690
func Fn11690(*base.Module, int32) int32

//go:linkname Fn11695 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11695
func Fn11695(*base.Module, int32, int32)

//go:linkname Fn11698 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11698
func Fn11698(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11699 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11699
func Fn11699(*base.Module, int32) int32

//go:linkname Fn11700 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11700
func Fn11700(*base.Module, int32, int32)

//go:linkname Fn11701 github.com/tyzerrr/spanneranalyzerwasm2go/p1.Fn11701
func Fn11701(*base.Module, int32, int32, int32)

//go:linkname Fn11723 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11723
func Fn11723(*base.Module, int32, int32, int32)

//go:linkname Fn11731 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11731
func Fn11731(*base.Module, int32) int32

//go:linkname Fn11749 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11749
func Fn11749(*base.Module, int32)

//go:linkname Fn11757 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11757
func Fn11757(*base.Module, int32, int32)

//go:linkname Fn11809 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11809
func Fn11809(*base.Module, int32) int32

//go:linkname Fn11810 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11810
func Fn11810(*base.Module, int32, int32)

//go:linkname Fn11818 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11818
func Fn11818(*base.Module, int32, int32) int32

//go:linkname Fn11820 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11820
func Fn11820(*base.Module, int32, int32) int32

//go:linkname Fn11824 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11824
func Fn11824(*base.Module, int64, int32, int32, int32) int32

//go:linkname Fn11827 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11827
func Fn11827(*base.Module, int32, int32) int32

//go:linkname Fn11830 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11830
func Fn11830(*base.Module, int32, int32, int32) int32

//go:linkname Fn11831 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11831
func Fn11831(*base.Module, int32) int32

//go:linkname Fn11865 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11865
func Fn11865(*base.Module, int32, int32, int32)

//go:linkname Fn11870 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11870
func Fn11870(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11881 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11881
func Fn11881(*base.Module, int32)

//go:linkname Fn11882 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11882
func Fn11882(*base.Module, int32)

//go:linkname Fn11885 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11885
func Fn11885(*base.Module, int32, int32) int32

//go:linkname Fn11889 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11889
func Fn11889(*base.Module, int32)

//go:linkname Fn11891 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11891
func Fn11891(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11898 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11898
func Fn11898(*base.Module, int32)

//go:linkname Fn11899 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn11899
func Fn11899(*base.Module, int32, int32, int32)

//go:linkname Fn11908 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11908
func Fn11908(*base.Module, int32, int32)

//go:linkname Fn11909 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11909
func Fn11909(*base.Module, int32, int32) int32

//go:linkname Fn11910 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11910
func Fn11910(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11914 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn11914
func Fn11914(*base.Module, int32) int32

//go:linkname Fn11916 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11916
func Fn11916(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11921 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11921
func Fn11921(*base.Module, int32)

//go:linkname Fn11922 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11922
func Fn11922(*base.Module, int32)

//go:linkname Fn11925 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11925
func Fn11925(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11927 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn11927
func Fn11927(*base.Module, int32, int32, int32)

//go:linkname Fn11951 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11951
func Fn11951(*base.Module, int32, int32, int32, int64, int32, int64) int32

//go:linkname Fn11983 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11983
func Fn11983(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11986 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn11986
func Fn11986(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12050 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12050
func Fn12050(*base.Module, int32, int32, int32) int32

//go:linkname Fn12051 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12051
func Fn12051(*base.Module, int32, int32)

//go:linkname Fn12057 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn12057
func Fn12057(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12110 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12110
func Fn12110(*base.Module, int32, int32, int32) int32

//go:linkname Fn12111 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12111
func Fn12111(*base.Module, int32, int32, int32) int32

//go:linkname Fn12113 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12113
func Fn12113(*base.Module, int32, int32, int32) int32

//go:linkname Fn12114 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12114
func Fn12114(*base.Module, int32, int32, int32) int32

//go:linkname Fn12118 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12118
func Fn12118(*base.Module, int32, int32, int32) int32

//go:linkname Fn12123 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12123
func Fn12123(*base.Module, int32, int32) int32

//go:linkname Fn12154 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12154
func Fn12154(*base.Module, int32, int32)

//go:linkname Fn12177 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12177
func Fn12177(*base.Module, int32, int32) int32

//go:linkname Fn12180 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn12180
func Fn12180(*base.Module, int32, int32) int32

//go:linkname Fn12190 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12190
func Fn12190(*base.Module, int32) int32

//go:linkname Fn12205 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn12205
func Fn12205(*base.Module, int64, int32, int32, int32) int32

//go:linkname Fn12215 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12215
func Fn12215(*base.Module, int32, int32, int32)

//go:linkname Fn12216 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12216
func Fn12216(*base.Module, int32, int32, int32) int32

//go:linkname Fn12218 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12218
func Fn12218(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12219 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12219
func Fn12219(*base.Module, int32, int32, int32)

//go:linkname Fn12229 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12229
func Fn12229(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12230 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12230
func Fn12230(*base.Module, int32) int32

//go:linkname Fn12231 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12231
func Fn12231(*base.Module, int32) int32

//go:linkname Fn12232 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12232
func Fn12232(*base.Module, int32, int32) int32

//go:linkname Fn12238 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12238
func Fn12238(*base.Module, int32, int32) int32

//go:linkname Fn12239 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12239
func Fn12239(*base.Module, int32, int32) int32

//go:linkname Fn12255 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12255
func Fn12255(*base.Module, int32, int32) int32

//go:linkname Fn12265 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12265
func Fn12265(*base.Module, int32, int32, int32)

//go:linkname Fn12322 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12322
func Fn12322(*base.Module, int32)

//go:linkname Fn12369 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12369
func Fn12369(*base.Module, int32, int32) int32

//go:linkname Fn12370 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12370
func Fn12370(*base.Module, int32, int32)

//go:linkname Fn12374 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12374
func Fn12374(*base.Module, int32)

//go:linkname Fn12377 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12377
func Fn12377(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12392 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12392
func Fn12392(*base.Module, int32, int32) int32

//go:linkname Fn12418 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12418
func Fn12418(*base.Module, int32, int32)

//go:linkname Fn12426 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn12426
func Fn12426(*base.Module, int32, int32, int32)

//go:linkname Fn12475 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn12475
func Fn12475(*base.Module, int32, int32)

//go:linkname Fn12484 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12484
func Fn12484(*base.Module, int32, int32, int32) int32

//go:linkname Fn12485 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12485
func Fn12485(*base.Module, int32, int32, int32)

//go:linkname Fn12500 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12500
func Fn12500(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn12512 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12512
func Fn12512(*base.Module, int32, int32) int32

//go:linkname Fn12531 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12531
func Fn12531(*base.Module, int32)

//go:linkname Fn12536 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12536
func Fn12536(*base.Module, int32)

//go:linkname Fn12557 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12557
func Fn12557(*base.Module, int32, int32)

//go:linkname Fn12566 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12566
func Fn12566(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12591 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12591
func Fn12591(*base.Module, int32, int32, int32) int32

//go:linkname Fn12593 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12593
func Fn12593(*base.Module, int32, int32) int32

//go:linkname Fn12594 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12594
func Fn12594(*base.Module, int32) int32

//go:linkname Fn12603 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12603
func Fn12603(*base.Module, int32, int32) int32

//go:linkname Fn12605 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn12605
func Fn12605(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12622 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12622
func Fn12622(*base.Module, int32, int32)

//go:linkname Fn12623 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12623
func Fn12623(*base.Module, int32)

//go:linkname Fn12659 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12659
func Fn12659(*base.Module, int32, int32)

//go:linkname Fn12671 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12671
func Fn12671(*base.Module, int32)

//go:linkname Fn12696 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12696
func Fn12696(*base.Module, int32)

//go:linkname Fn12709 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12709
func Fn12709(*base.Module, int32) int32

//go:linkname Fn12755 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12755
func Fn12755(*base.Module, int32, int32)

//go:linkname Fn12773 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12773
func Fn12773(*base.Module, int32)

//go:linkname Fn12841 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12841
func Fn12841(*base.Module, int32)

//go:linkname Fn12876 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12876
func Fn12876(*base.Module, int32) int32

//go:linkname Fn12896 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12896
func Fn12896(*base.Module, int32)

//go:linkname Fn12909 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12909
func Fn12909(*base.Module, int64, int32) int64

//go:linkname Fn12933 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn12933
func Fn12933(*base.Module, int32)

//go:linkname Fn12968 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12968
func Fn12968(*base.Module, int32)

//go:linkname Fn12992 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn12992
func Fn12992(*base.Module, int32)

//go:linkname Fn13001 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13001
func Fn13001(*base.Module, int32)

//go:linkname Fn13035 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13035
func Fn13035(*base.Module, int32, int32, int32)

//go:linkname Fn13083 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13083
func Fn13083(*base.Module, int32)

//go:linkname Fn13084 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13084
func Fn13084(*base.Module, int32)

//go:linkname Fn13085 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13085
func Fn13085(*base.Module, int32, int32)

//go:linkname Fn13220 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13220
func Fn13220(*base.Module, int32)

//go:linkname Fn13263 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13263
func Fn13263(*base.Module, int32)

//go:linkname Fn13264 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13264
func Fn13264(*base.Module, int32)

//go:linkname Fn13268 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13268
func Fn13268(*base.Module, int32)

//go:linkname Fn13271 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13271
func Fn13271(*base.Module, int32) int32

//go:linkname Fn13309 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13309
func Fn13309(*base.Module, int32)

//go:linkname Fn13337 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13337
func Fn13337(*base.Module, int32)

//go:linkname Fn13402 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13402
func Fn13402(*base.Module, int32, int32)

//go:linkname Fn13404 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13404
func Fn13404(*base.Module, int32, int32)

//go:linkname Fn13505 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13505
func Fn13505(*base.Module, int32)

//go:linkname Fn13554 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13554
func Fn13554(*base.Module, int32)

//go:linkname Fn13585 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13585
func Fn13585(*base.Module, int32)

//go:linkname Fn13604 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13604
func Fn13604(*base.Module, int32)

//go:linkname Fn13605 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13605
func Fn13605(*base.Module, int32, int32)

//go:linkname Fn13606 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13606
func Fn13606(*base.Module, int32)

//go:linkname Fn13616 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13616
func Fn13616(*base.Module, int32, int32)

//go:linkname Fn13650 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13650
func Fn13650(*base.Module, int32, int32)

//go:linkname Fn13653 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13653
func Fn13653(*base.Module, int32, int32)

//go:linkname Fn13656 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13656
func Fn13656(*base.Module, int32)

//go:linkname Fn13668 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn13668
func Fn13668(*base.Module, int32)

//go:linkname Fn13669 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13669
func Fn13669(*base.Module, int32)

//go:linkname Fn13670 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn13670
func Fn13670(*base.Module, int32) int32

//go:linkname Fn13685 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13685
func Fn13685(*base.Module, int32, int32)

//go:linkname Fn13718 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn13718
func Fn13718(*base.Module, int32, int32)

//go:linkname Fn13719 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13719
func Fn13719(*base.Module, int32, int32)

//go:linkname Fn13731 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13731
func Fn13731(*base.Module, int32) int32

//go:linkname Fn13735 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13735
func Fn13735(*base.Module, int32, int32) int32

//go:linkname Fn13738 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13738
func Fn13738(*base.Module, int32)

//go:linkname Fn13818 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13818
func Fn13818(*base.Module, int32) int32

//go:linkname Fn13922 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13922
func Fn13922(*base.Module, int32, int32)

//go:linkname Fn13927 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13927
func Fn13927(*base.Module, int32, int32)

//go:linkname Fn13949 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13949
func Fn13949(*base.Module, int32) int32

//go:linkname Fn13959 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13959
func Fn13959(*base.Module, int32) int32

//go:linkname Fn13960 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13960
func Fn13960(*base.Module, int32, int32) int32

//go:linkname Fn13963 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13963
func Fn13963(*base.Module, int32, int32)

//go:linkname Fn13965 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn13965
func Fn13965(*base.Module, int32)

//go:linkname Fn14005 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn14005
func Fn14005(*base.Module, int32, int32)

//go:linkname Fn14019 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn14019
func Fn14019(*base.Module) int32

//go:linkname Fn14038 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14038
func Fn14038(*base.Module, int32)

//go:linkname Fn14111 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14111
func Fn14111(*base.Module, int32, int32) int32

//go:linkname Fn14129 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14129
func Fn14129(*base.Module, int32)

//go:linkname Fn14275 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn14275
func Fn14275(*base.Module, int32, float64, float64, int32) int32

//go:linkname Fn14306 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn14306
func Fn14306(*base.Module, int32)

//go:linkname Fn14307 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn14307
func Fn14307(*base.Module, int32, int32)

//go:linkname Fn14538 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14538
func Fn14538(*base.Module, int32) int32

//go:linkname Fn14545 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14545
func Fn14545(*base.Module, int32, int32)

//go:linkname Fn14574 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14574
func Fn14574(*base.Module, int32, float64)

//go:linkname Fn14598 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14598
func Fn14598(*base.Module, int32) int32

//go:linkname Fn14599 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14599
func Fn14599(*base.Module, int32) int32

//go:linkname Fn14802 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn14802
func Fn14802(*base.Module, int32, int64) int64

//go:linkname Fn14812 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn14812
func Fn14812(*base.Module, int32, int32, int32)

//go:linkname Fn14815 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn14815
func Fn14815(*base.Module, int32, int32, int32)

//go:linkname Fn14824 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn14824
func Fn14824(*base.Module, int32, int32)

//go:linkname Fn14856 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14856
func Fn14856(*base.Module, int32)

//go:linkname Fn14982 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn14982
func Fn14982(*base.Module, int32)

//go:linkname Fn15043 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15043
func Fn15043(*base.Module, int32, int32)

//go:linkname Fn15085 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15085
func Fn15085(*base.Module, int32)

//go:linkname Fn15175 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15175
func Fn15175(*base.Module, int32)

//go:linkname Fn15176 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15176
func Fn15176(*base.Module, int32, int32, int32)

//go:linkname Fn15199 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn15199
func Fn15199(*base.Module, int32, int32, int32)

//go:linkname Fn15211 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15211
func Fn15211(*base.Module, int32)

//go:linkname Fn15214 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15214
func Fn15214(*base.Module, int32)

//go:linkname Fn15215 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15215
func Fn15215(*base.Module, int32)

//go:linkname Fn15220 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15220
func Fn15220(*base.Module, int32, int32)

//go:linkname Fn15224 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15224
func Fn15224(*base.Module, int32)

//go:linkname Fn15227 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15227
func Fn15227(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15228 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn15228
func Fn15228(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn15246 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15246
func Fn15246(*base.Module, int32, int32, int32)

//go:linkname Fn15258 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15258
func Fn15258(*base.Module, int32)

//go:linkname Fn15264 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15264
func Fn15264(*base.Module, int32, int32)

//go:linkname Fn15307 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15307
func Fn15307(*base.Module, int32)

//go:linkname Fn15314 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15314
func Fn15314(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15365 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15365
func Fn15365(*base.Module, int32, int32) int32

//go:linkname Fn15391 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15391
func Fn15391(*base.Module, int32, int32) int32

//go:linkname Fn15454 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15454
func Fn15454(*base.Module, int32)

//go:linkname Fn15455 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15455
func Fn15455(*base.Module, int32)

//go:linkname Fn15474 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15474
func Fn15474(*base.Module, int32, int32) int32

//go:linkname Fn15498 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15498
func Fn15498(*base.Module, int32, int32) int32

//go:linkname Fn15504 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15504
func Fn15504(*base.Module, int32, int32) int32

//go:linkname Fn15511 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15511
func Fn15511(*base.Module, int32, int32)

//go:linkname Fn15513 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15513
func Fn15513(*base.Module, int32)

//go:linkname Fn15527 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15527
func Fn15527(*base.Module, int32) int32

//go:linkname Fn15544 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15544
func Fn15544(*base.Module, int32) int32

//go:linkname Fn15558 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15558
func Fn15558(*base.Module, int32) int32

//go:linkname Fn15570 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15570
func Fn15570(*base.Module, int32, int32) int32

//go:linkname Fn15579 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15579
func Fn15579(*base.Module, int32, int32) int32

//go:linkname Fn15603 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15603
func Fn15603(*base.Module, int32, int32, int32)

//go:linkname Fn15605 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15605
func Fn15605(*base.Module, int32, int32)

//go:linkname Fn15611 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15611
func Fn15611(*base.Module, int32, int32, int32)

//go:linkname Fn15628 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15628
func Fn15628(*base.Module, int32, int32) int32

//go:linkname Fn15669 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15669
func Fn15669(*base.Module, int32, int32)

//go:linkname Fn15680 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15680
func Fn15680(*base.Module, int32)

//go:linkname Fn15681 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15681
func Fn15681(*base.Module, int32, int32)

//go:linkname Fn15686 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15686
func Fn15686(*base.Module, int32, int32)

//go:linkname Fn15687 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15687
func Fn15687(*base.Module, int32)

//go:linkname Fn15691 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15691
func Fn15691(*base.Module, int32)

//go:linkname Fn15696 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15696
func Fn15696(*base.Module, int32, int32)

//go:linkname Fn15700 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15700
func Fn15700(*base.Module, int32)

//go:linkname Fn15705 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15705
func Fn15705(*base.Module, int32)

//go:linkname Fn15708 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15708
func Fn15708(*base.Module, int32)

//go:linkname Fn15709 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15709
func Fn15709(*base.Module, int32, int32)

//go:linkname Fn15711 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15711
func Fn15711(*base.Module, int32, int32)

//go:linkname Fn15712 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15712
func Fn15712(*base.Module, int32) int32

//go:linkname Fn15718 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15718
func Fn15718(*base.Module, int32, int32)

//go:linkname Fn15729 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15729
func Fn15729(*base.Module, int32)

//go:linkname Fn15731 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15731
func Fn15731(*base.Module, int32, int32)

//go:linkname Fn15733 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15733
func Fn15733(*base.Module, int32, int32)

//go:linkname Fn15769 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15769
func Fn15769(*base.Module, int32, int32, int32)

//go:linkname Fn15771 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15771
func Fn15771(*base.Module, int32, int32, int32) int32

//go:linkname Fn15772 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15772
func Fn15772(*base.Module, int32, int32, int32)

//go:linkname Fn15775 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15775
func Fn15775(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15778 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15778
func Fn15778(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15780 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15780
func Fn15780(*base.Module, int32, int32, int32)

//go:linkname Fn15782 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15782
func Fn15782(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15783 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn15783
func Fn15783(*base.Module, int32, int32, int32)

//go:linkname Fn15785 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn15785
func Fn15785(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn15797 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15797
func Fn15797(*base.Module, int32) int32

//go:linkname Fn15799 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15799
func Fn15799(*base.Module, int32, int32)

//go:linkname Fn15800 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15800
func Fn15800(*base.Module, int32, int32, int32) int32

//go:linkname Fn15811 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15811
func Fn15811(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15812 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15812
func Fn15812(*base.Module, int32)

//go:linkname Fn15813 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15813
func Fn15813(*base.Module, int32)

//go:linkname Fn15817 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15817
func Fn15817(*base.Module, int32, int32)

//go:linkname Fn15825 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15825
func Fn15825(*base.Module, int32, int32) int32

//go:linkname Fn15842 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15842
func Fn15842(*base.Module, int32)

//go:linkname Fn15883 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15883
func Fn15883(*base.Module, int32)

//go:linkname Fn15901 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15901
func Fn15901(*base.Module, int32, int32, int32)

//go:linkname Fn15945 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15945
func Fn15945(*base.Module, int32)

//go:linkname Fn15972 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15972
func Fn15972(*base.Module, int32, int32, int32) int32

//go:linkname Fn15974 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15974
func Fn15974(*base.Module, int32)

//go:linkname Fn15975 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15975
func Fn15975(*base.Module, int32)

//go:linkname Fn15982 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15982
func Fn15982(*base.Module, int32, int32)

//go:linkname Fn15983 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15983
func Fn15983(*base.Module, int32, int32)

//go:linkname Fn15984 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn15984
func Fn15984(*base.Module, int32, int32, int32) int32

//go:linkname Fn15987 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn15987
func Fn15987(*base.Module, int32) int32

//go:linkname Fn15988 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn15988
func Fn15988(*base.Module, int32) int32

//go:linkname Fn15989 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn15989
func Fn15989(*base.Module, int32)

//go:linkname Fn15995 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn15995
func Fn15995(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16020 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16020
func Fn16020(*base.Module, int32, int32, int32)

//go:linkname Fn16022 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16022
func Fn16022(*base.Module, int32) int32

//go:linkname Fn16323 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16323
func Fn16323(*base.Module, int32, int32, int32)

//go:linkname Fn16340 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16340
func Fn16340(*base.Module, int32)

//go:linkname Fn16341 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16341
func Fn16341(*base.Module, int32)

//go:linkname Fn16343 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16343
func Fn16343(*base.Module, int32)

//go:linkname Fn16356 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16356
func Fn16356(*base.Module, int32)

//go:linkname Fn16359 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16359
func Fn16359(*base.Module, int32, int32) int32

//go:linkname Fn16361 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16361
func Fn16361(*base.Module, int32)

//go:linkname Fn16419 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16419
func Fn16419(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16451 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16451
func Fn16451(*base.Module, int32, int32)

//go:linkname Fn16453 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16453
func Fn16453(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16463 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16463
func Fn16463(*base.Module, int32) int32

//go:linkname Fn16480 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16480
func Fn16480(*base.Module, int32, int32)

//go:linkname Fn16503 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16503
func Fn16503(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16505 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16505
func Fn16505(*base.Module, int32, int32, int32)

//go:linkname Fn16508 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16508
func Fn16508(*base.Module, int32, int32)

//go:linkname Fn16516 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16516
func Fn16516(*base.Module, int32) int32

//go:linkname Fn16518 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16518
func Fn16518(*base.Module, int32) int32

//go:linkname Fn16525 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16525
func Fn16525(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16554 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16554
func Fn16554(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16562 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16562
func Fn16562(*base.Module, int32) int32

//go:linkname Fn16584 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16584
func Fn16584(*base.Module, int32)

//go:linkname Fn16596 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16596
func Fn16596(*base.Module, int32) int32

//go:linkname Fn16606 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16606
func Fn16606(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16629 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16629
func Fn16629(*base.Module, int32, int32)

//go:linkname Fn16634 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16634
func Fn16634(*base.Module, int32)

//go:linkname Fn16639 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16639
func Fn16639(*base.Module, int32)

//go:linkname Fn16668 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16668
func Fn16668(*base.Module, int32) int32

//go:linkname Fn16729 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16729
func Fn16729(*base.Module, int32)

//go:linkname Fn16739 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16739
func Fn16739(*base.Module, int32) int32

//go:linkname Fn16761 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16761
func Fn16761(*base.Module, int32)

//go:linkname Fn16781 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16781
func Fn16781(*base.Module, int32)

//go:linkname Fn16869 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16869
func Fn16869(*base.Module, int32)

//go:linkname Fn16883 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16883
func Fn16883(*base.Module, int32) int32

//go:linkname Fn16908 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16908
func Fn16908(*base.Module, int32) int32

//go:linkname Fn16910 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn16910
func Fn16910(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16949 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn16949
func Fn16949(*base.Module, int32, int32)

//go:linkname Fn16954 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16954
func Fn16954(*base.Module, int32, int32)

//go:linkname Fn16959 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16959
func Fn16959(*base.Module, int32) int32

//go:linkname Fn16992 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn16992
func Fn16992(*base.Module, int32) int32

//go:linkname Fn16995 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn16995
func Fn16995(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17007 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn17007
func Fn17007(*base.Module, int32, int32)

//go:linkname Fn17009 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17009
func Fn17009(*base.Module, int32)

//go:linkname Fn17010 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17010
func Fn17010(*base.Module, int32)

//go:linkname Fn17011 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17011
func Fn17011(*base.Module, int32) int32

//go:linkname Fn17027 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17027
func Fn17027(*base.Module, int32) int32

//go:linkname Fn17114 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17114
func Fn17114(*base.Module, int32) int32

//go:linkname Fn17123 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn17123
func Fn17123(*base.Module, int32, int32)

//go:linkname Fn17237 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17237
func Fn17237(*base.Module, int32) int32

//go:linkname Fn17275 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17275
func Fn17275(*base.Module, int32) int32

//go:linkname Fn17276 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17276
func Fn17276(*base.Module, int32)

//go:linkname Fn17288 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17288
func Fn17288(*base.Module, int32)

//go:linkname Fn17289 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17289
func Fn17289(*base.Module, int32)

//go:linkname Fn17302 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17302
func Fn17302(*base.Module, int32)

//go:linkname Fn17304 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17304
func Fn17304(*base.Module, int32)

//go:linkname Fn17326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17326
func Fn17326(*base.Module, int32)

//go:linkname Fn17327 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17327
func Fn17327(*base.Module, int32)

//go:linkname Fn17343 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17343
func Fn17343(*base.Module, int32) int32

//go:linkname Fn17352 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17352
func Fn17352(*base.Module, int32, int32)

//go:linkname Fn17401 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17401
func Fn17401(*base.Module, int32) int32

//go:linkname Fn17430 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17430
func Fn17430(*base.Module, int32) int32

//go:linkname Fn17443 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17443
func Fn17443(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17513 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17513
func Fn17513(*base.Module, int32, int32)

//go:linkname Fn17514 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17514
func Fn17514(*base.Module, int32)

//go:linkname Fn17515 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17515
func Fn17515(*base.Module, int32)

//go:linkname Fn17519 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17519
func Fn17519(*base.Module, int32) int32

//go:linkname Fn17548 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17548
func Fn17548(*base.Module, int32) int32

//go:linkname Fn17599 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17599
func Fn17599(*base.Module, int32) int32

//go:linkname Fn17610 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17610
func Fn17610(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17643 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17643
func Fn17643(*base.Module, int32, int32)

//go:linkname Fn17672 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17672
func Fn17672(*base.Module, int32) int32

//go:linkname Fn17673 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17673
func Fn17673(*base.Module, int32)

//go:linkname Fn17674 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17674
func Fn17674(*base.Module, int32)

//go:linkname Fn17690 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17690
func Fn17690(*base.Module, int32) int32

//go:linkname Fn17696 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17696
func Fn17696(*base.Module, int32, int32)

//go:linkname Fn17722 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17722
func Fn17722(*base.Module, int32) int32

//go:linkname Fn17723 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17723
func Fn17723(*base.Module, int32)

//go:linkname Fn17724 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17724
func Fn17724(*base.Module, int32)

//go:linkname Fn17725 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17725
func Fn17725(*base.Module, int32)

//go:linkname Fn17744 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17744
func Fn17744(*base.Module, int32)

//go:linkname Fn17745 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn17745
func Fn17745(*base.Module, int32)

//go:linkname Fn17747 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17747
func Fn17747(*base.Module, int32) int32

//go:linkname Fn17760 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17760
func Fn17760(*base.Module, int32) int32

//go:linkname Fn17774 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17774
func Fn17774(*base.Module, int32)

//go:linkname Fn17775 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17775
func Fn17775(*base.Module, int32)

//go:linkname Fn17786 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17786
func Fn17786(*base.Module, int32) int32

//go:linkname Fn17787 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17787
func Fn17787(*base.Module, int32)

//go:linkname Fn17799 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17799
func Fn17799(*base.Module, int32) int32

//go:linkname Fn17801 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn17801
func Fn17801(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17874 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17874
func Fn17874(*base.Module, int32)

//go:linkname Fn17875 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17875
func Fn17875(*base.Module, int32)

//go:linkname Fn17879 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn17879
func Fn17879(*base.Module, int32) int32

//go:linkname Fn18060 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18060
func Fn18060(*base.Module, int32) int32

//go:linkname Fn18061 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18061
func Fn18061(*base.Module, int32)

//go:linkname Fn18086 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18086
func Fn18086(*base.Module, int32)

//go:linkname Fn18092 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18092
func Fn18092(*base.Module, int32)

//go:linkname Fn18120 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18120
func Fn18120(*base.Module, int32) int32

//go:linkname Fn18131 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18131
func Fn18131(*base.Module, int32)

//go:linkname Fn18132 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18132
func Fn18132(*base.Module, int32)

//go:linkname Fn18133 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18133
func Fn18133(*base.Module, int32)

//go:linkname Fn18134 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn18134
func Fn18134(*base.Module, int32)

//go:linkname Fn18172 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18172
func Fn18172(*base.Module, int32) int32

//go:linkname Fn18173 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18173
func Fn18173(*base.Module, int32)

//go:linkname Fn18187 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18187
func Fn18187(*base.Module, int32) int32

//go:linkname Fn18202 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18202
func Fn18202(*base.Module, int32)

//go:linkname Fn18212 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18212
func Fn18212(*base.Module, int32) int32

//go:linkname Fn18213 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18213
func Fn18213(*base.Module, int32)

//go:linkname Fn18233 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn18233
func Fn18233(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18253 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn18253
func Fn18253(*base.Module, int32, int32)

//go:linkname Fn18254 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18254
func Fn18254(*base.Module, int32)

//go:linkname Fn18255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18255
func Fn18255(*base.Module, int32)

//go:linkname Fn18258 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18258
func Fn18258(*base.Module, int32) int32

//go:linkname Fn18316 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn18316
func Fn18316(*base.Module, int32, int32, int32)

//go:linkname Fn18317 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18317
func Fn18317(*base.Module, int32) int32

//go:linkname Fn18325 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18325
func Fn18325(*base.Module, int32, int32)

//go:linkname Fn18412 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18412
func Fn18412(*base.Module, int32) int32

//go:linkname Fn18413 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18413
func Fn18413(*base.Module, int32, int32, int32) int32

//go:linkname Fn18485 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18485
func Fn18485(*base.Module, int32) int32

//go:linkname Fn18599 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18599
func Fn18599(*base.Module, int32) int32

//go:linkname Fn18623 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18623
func Fn18623(*base.Module, int32) int32

//go:linkname Fn18678 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18678
func Fn18678(*base.Module, int32) int32

//go:linkname Fn18709 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18709
func Fn18709(*base.Module, int32) int32

//go:linkname Fn18746 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18746
func Fn18746(*base.Module, int32) int32

//go:linkname Fn18771 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18771
func Fn18771(*base.Module, int32) int32

//go:linkname Fn18798 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18798
func Fn18798(*base.Module, int32) int32

//go:linkname Fn18809 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18809
func Fn18809(*base.Module, int32) int32

//go:linkname Fn18810 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18810
func Fn18810(*base.Module, int32)

//go:linkname Fn18822 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18822
func Fn18822(*base.Module, int32) int32

//go:linkname Fn18823 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18823
func Fn18823(*base.Module, int32)

//go:linkname Fn18895 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18895
func Fn18895(*base.Module, int32) int32

//go:linkname Fn18936 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18936
func Fn18936(*base.Module, int32) int32

//go:linkname Fn18947 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18947
func Fn18947(*base.Module, int32) int32

//go:linkname Fn18948 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18948
func Fn18948(*base.Module, int32)

//go:linkname Fn18949 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18949
func Fn18949(*base.Module, int32)

//go:linkname Fn18984 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18984
func Fn18984(*base.Module, int32) int32

//go:linkname Fn18985 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn18985
func Fn18985(*base.Module, int32)

//go:linkname Fn19011 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19011
func Fn19011(*base.Module, int32) int32

//go:linkname Fn19065 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19065
func Fn19065(*base.Module, int32)

//go:linkname Fn19103 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19103
func Fn19103(*base.Module, int32) int32

//go:linkname Fn19177 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19177
func Fn19177(*base.Module, int32) int32

//go:linkname Fn19178 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19178
func Fn19178(*base.Module, int32)

//go:linkname Fn19213 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19213
func Fn19213(*base.Module, int32) int32

//go:linkname Fn19243 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19243
func Fn19243(*base.Module, int32) int32

//go:linkname Fn19431 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19431
func Fn19431(*base.Module, int32)

//go:linkname Fn19442 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn19442
func Fn19442(*base.Module, int32) int32

//go:linkname Fn20053 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20053
func Fn20053(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn20077 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20077
func Fn20077(*base.Module, int32)

//go:linkname Fn20105 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20105
func Fn20105(*base.Module, int32)

//go:linkname Fn20108 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20108
func Fn20108(*base.Module, int32)

//go:linkname Fn20112 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20112
func Fn20112(*base.Module, int32)

//go:linkname Fn20117 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20117
func Fn20117(*base.Module, int32)

//go:linkname Fn20121 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20121
func Fn20121(*base.Module, int32) int32

//go:linkname Fn20152 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20152
func Fn20152(*base.Module, int32, int32)

//go:linkname Fn20154 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20154
func Fn20154(*base.Module, int32, int32)

//go:linkname Fn20156 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20156
func Fn20156(*base.Module, int32, int32)

//go:linkname Fn20189 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20189
func Fn20189(*base.Module, int32)

//go:linkname Fn20190 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20190
func Fn20190(*base.Module, int32)

//go:linkname Fn20196 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20196
func Fn20196(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20198 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20198
func Fn20198(*base.Module, int32)

//go:linkname Fn20199 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20199
func Fn20199(*base.Module, int32)

//go:linkname Fn20200 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20200
func Fn20200(*base.Module, int32)

//go:linkname Fn20211 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20211
func Fn20211(*base.Module, int32)

//go:linkname Fn20214 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20214
func Fn20214(*base.Module, int32) int32

//go:linkname Fn20215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20215
func Fn20215(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn20240 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20240
func Fn20240(*base.Module, int32)

//go:linkname Fn20253 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20253
func Fn20253(*base.Module, int32)

//go:linkname Fn20257 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20257
func Fn20257(*base.Module, int32)

//go:linkname Fn20260 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20260
func Fn20260(*base.Module, int32)

//go:linkname Fn20266 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20266
func Fn20266(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn20278 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20278
func Fn20278(*base.Module, int32)

//go:linkname Fn20282 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20282
func Fn20282(*base.Module, int32)

//go:linkname Fn20297 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20297
func Fn20297(*base.Module, int32)

//go:linkname Fn20298 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20298
func Fn20298(*base.Module, int32)

//go:linkname Fn20307 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20307
func Fn20307(*base.Module, int32)

//go:linkname Fn20317 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20317
func Fn20317(*base.Module, int32)

//go:linkname Fn20338 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20338
func Fn20338(*base.Module, int32)

//go:linkname Fn20356 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20356
func Fn20356(*base.Module, int32)

//go:linkname Fn20368 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20368
func Fn20368(*base.Module, int32, int32, int32)

//go:linkname Fn20375 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20375
func Fn20375(*base.Module, int32, int32, int32)

//go:linkname Fn20381 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20381
func Fn20381(*base.Module, int32, int32, int32)

//go:linkname Fn20383 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20383
func Fn20383(*base.Module, int32, int32, int32)

//go:linkname Fn20412 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20412
func Fn20412(*base.Module, int32, int32, int32)

//go:linkname Fn20420 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn20420
func Fn20420(*base.Module, int32, int32, int32)

//go:linkname Fn20423 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20423
func Fn20423(*base.Module, int32, int32, int32)

//go:linkname Fn20425 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20425
func Fn20425(*base.Module, int32, int32, int32)

//go:linkname Fn20427 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20427
func Fn20427(*base.Module, int32, int32, int32)

//go:linkname Fn20430 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20430
func Fn20430(*base.Module, int32, int32, int32)

//go:linkname Fn20440 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn20440
func Fn20440(*base.Module, int32, int32, int32)

//go:linkname Fn20450 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20450
func Fn20450(*base.Module, int32, int32, int32)

//go:linkname Fn20452 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20452
func Fn20452(*base.Module, int32, int32, int32)

//go:linkname Fn20454 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20454
func Fn20454(*base.Module, int32, int32, int32)

//go:linkname Fn20459 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn20459
func Fn20459(*base.Module, int32, int32, int32)

//go:linkname Fn20461 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20461
func Fn20461(*base.Module, int32, int32, int32)

//go:linkname Fn20463 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn20463
func Fn20463(*base.Module, int32, int32, int32)

//go:linkname Fn20481 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20481
func Fn20481(*base.Module, int32, int32, int32)

//go:linkname Fn20483 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn20483
func Fn20483(*base.Module, int32, int32, int32)

//go:linkname Fn20547 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20547
func Fn20547(*base.Module, int32, int32, int32)

//go:linkname Fn20838 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn20838
func Fn20838(*base.Module, int32, int32)

//go:linkname Fn20846 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20846
func Fn20846(*base.Module, int32, int32, int32)

//go:linkname Fn20850 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20850
func Fn20850(*base.Module, int32, int32)

//go:linkname Fn20855 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20855
func Fn20855(*base.Module, int32, int32)

//go:linkname Fn20866 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20866
func Fn20866(*base.Module, int32, int32)

//go:linkname Fn20993 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn20993
func Fn20993(*base.Module, int32)

//go:linkname Fn20997 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn20997
func Fn20997(*base.Module, int32)

//go:linkname Fn21005 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn21005
func Fn21005(*base.Module, int32)

//go:linkname Fn21009 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21009
func Fn21009(*base.Module, int32) int32

//go:linkname Fn21012 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21012
func Fn21012(*base.Module, int32) int32

//go:linkname Fn21022 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21022
func Fn21022(*base.Module, int32) int32

//go:linkname Fn21025 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21025
func Fn21025(*base.Module, int32) int32

//go:linkname Fn21034 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21034
func Fn21034(*base.Module, int32) int32

//go:linkname Fn21037 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21037
func Fn21037(*base.Module, int32) int32

//go:linkname Fn21044 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21044
func Fn21044(*base.Module, int32)

//go:linkname Fn21045 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21045
func Fn21045(*base.Module, int32) int32

//go:linkname Fn21050 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21050
func Fn21050(*base.Module, int32, int32)

//go:linkname Fn21051 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21051
func Fn21051(*base.Module, int32) int32

//go:linkname Fn21056 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21056
func Fn21056(*base.Module, int32)

//go:linkname Fn21057 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21057
func Fn21057(*base.Module, int32) int32

//go:linkname Fn21058 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21058
func Fn21058(*base.Module, int32) int32

//go:linkname Fn21061 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21061
func Fn21061(*base.Module, int32) int32

//go:linkname Fn21064 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21064
func Fn21064(*base.Module, int32) int32

//go:linkname Fn21067 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21067
func Fn21067(*base.Module, int32) int32

//go:linkname Fn21085 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21085
func Fn21085(*base.Module, int32) int32

//go:linkname Fn21120 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn21120
func Fn21120(*base.Module, int32)

//go:linkname Fn21123 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21123
func Fn21123(*base.Module, int32) int32

//go:linkname Fn21131 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21131
func Fn21131(*base.Module, int32) int32

//go:linkname Fn21139 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21139
func Fn21139(*base.Module, int32) int32

//go:linkname Fn21147 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21147
func Fn21147(*base.Module, int32) int32

//go:linkname Fn21158 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21158
func Fn21158(*base.Module, int32)

//go:linkname Fn21171 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21171
func Fn21171(*base.Module, int32)

//go:linkname Fn21175 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21175
func Fn21175(*base.Module, int32) int32

//go:linkname Fn21188 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21188
func Fn21188(*base.Module, int32) int32

//go:linkname Fn21207 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21207
func Fn21207(*base.Module, int32)

//go:linkname Fn21213 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21213
func Fn21213(*base.Module, int32)

//go:linkname Fn21214 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21214
func Fn21214(*base.Module, int32) int32

//go:linkname Fn21215 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21215
func Fn21215(*base.Module, int32) int32

//go:linkname Fn21229 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21229
func Fn21229(*base.Module, int32) int32

//go:linkname Fn21232 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21232
func Fn21232(*base.Module, int32) int32

//go:linkname Fn21233 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21233
func Fn21233(*base.Module, int32) int32

//go:linkname Fn21236 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21236
func Fn21236(*base.Module, int32) int32

//go:linkname Fn21239 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21239
func Fn21239(*base.Module, int32) int32

//go:linkname Fn21242 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21242
func Fn21242(*base.Module, int32)

//go:linkname Fn21247 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21247
func Fn21247(*base.Module, int32) int32

//go:linkname Fn21265 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21265
func Fn21265(*base.Module, int32) int32

//go:linkname Fn21271 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn21271
func Fn21271(*base.Module, int32)

//go:linkname Fn21275 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21275
func Fn21275(*base.Module, int32) int32

//go:linkname Fn21281 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21281
func Fn21281(*base.Module, int32) int32

//go:linkname Fn21300 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21300
func Fn21300(*base.Module, int32) int32

//go:linkname Fn21303 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21303
func Fn21303(*base.Module, int32) int32

//go:linkname Fn21307 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn21307
func Fn21307(*base.Module, int32)

//go:linkname Fn21311 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21311
func Fn21311(*base.Module, int32) int32

//go:linkname Fn21323 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21323
func Fn21323(*base.Module, int32)

//go:linkname Fn21324 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21324
func Fn21324(*base.Module, int32) int32

//go:linkname Fn21325 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21325
func Fn21325(*base.Module, int32) int32

//go:linkname Fn21329 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21329
func Fn21329(*base.Module, int32) int32

//go:linkname Fn21336 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21336
func Fn21336(*base.Module, int32)

//go:linkname Fn21340 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21340
func Fn21340(*base.Module, int32) int32

//go:linkname Fn21347 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21347
func Fn21347(*base.Module, int32) int32

//go:linkname Fn21358 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21358
func Fn21358(*base.Module, int32)

//go:linkname Fn21362 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21362
func Fn21362(*base.Module, int32) int32

//go:linkname Fn21378 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21378
func Fn21378(*base.Module, int32) int32

//go:linkname Fn21408 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21408
func Fn21408(*base.Module, int32) int32

//go:linkname Fn21420 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21420
func Fn21420(*base.Module, int32) int32

//go:linkname Fn21423 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21423
func Fn21423(*base.Module, int32) int32

//go:linkname Fn21439 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21439
func Fn21439(*base.Module, int32) int32

//go:linkname Fn21443 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21443
func Fn21443(*base.Module, int32) int32

//go:linkname Fn21444 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21444
func Fn21444(*base.Module, int32) int32

//go:linkname Fn21450 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21450
func Fn21450(*base.Module, int32) int32

//go:linkname Fn21474 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21474
func Fn21474(*base.Module, int32)

//go:linkname Fn21480 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21480
func Fn21480(*base.Module, int32) int32

//go:linkname Fn21486 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn21486
func Fn21486(*base.Module, int32)

//go:linkname Fn21506 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn21506
func Fn21506(*base.Module, int32)

//go:linkname Fn21511 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21511
func Fn21511(*base.Module, int32)

//go:linkname Fn21515 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21515
func Fn21515(*base.Module, int32) int32

//go:linkname Fn21609 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21609
func Fn21609(*base.Module, int32) int32

//go:linkname Fn21663 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21663
func Fn21663(*base.Module, int32)

//go:linkname Fn21698 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21698
func Fn21698(*base.Module, int32) int32

//go:linkname Fn21714 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21714
func Fn21714(*base.Module, int32)

//go:linkname Fn21715 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21715
func Fn21715(*base.Module, int32) int32

//go:linkname Fn21716 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21716
func Fn21716(*base.Module, int32) int32

//go:linkname Fn21734 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21734
func Fn21734(*base.Module, int32)

//go:linkname Fn21736 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn21736
func Fn21736(*base.Module, int32) int32

//go:linkname Fn21741 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21741
func Fn21741(*base.Module, int32)

//go:linkname Fn21743 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21743
func Fn21743(*base.Module, int32) int32

//go:linkname Fn21746 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21746
func Fn21746(*base.Module, int32) int32

//go:linkname Fn21757 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21757
func Fn21757(*base.Module, int32)

//go:linkname Fn21766 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21766
func Fn21766(*base.Module, int32) int32

//go:linkname Fn21782 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21782
func Fn21782(*base.Module, int32) int32

//go:linkname Fn21803 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn21803
func Fn21803(*base.Module, int32) int32

//go:linkname Fn22038 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22038
func Fn22038(*base.Module, int32, int32)

//go:linkname Fn22570 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22570
func Fn22570(*base.Module, int32)

//go:linkname Fn22578 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn22578
func Fn22578(*base.Module, int32, int32)

//go:linkname Fn22598 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22598
func Fn22598(*base.Module, int32)

//go:linkname Fn22613 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22613
func Fn22613(*base.Module, int32, int32)

//go:linkname Fn22638 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn22638
func Fn22638(*base.Module, int32, int32, int32) int32

//go:linkname Fn22648 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22648
func Fn22648(*base.Module, int32)

//go:linkname Fn22678 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22678
func Fn22678(*base.Module, int32, int32)

//go:linkname Fn22690 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22690
func Fn22690(*base.Module, int32)

//go:linkname Fn22693 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22693
func Fn22693(*base.Module, int32)

//go:linkname Fn22808 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22808
func Fn22808(*base.Module, int32, int32) int32

//go:linkname Fn22831 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn22831
func Fn22831(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn22837 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn22837
func Fn22837(*base.Module, int32)

//go:linkname Fn22882 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22882
func Fn22882(*base.Module, int32, int32, int32)

//go:linkname Fn22940 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn22940
func Fn22940(*base.Module, int32)

//go:linkname Fn22975 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn22975
func Fn22975(*base.Module, int32, int32) int32

//go:linkname Fn23156 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn23156
func Fn23156(*base.Module, int32)

//go:linkname Fn23158 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23158
func Fn23158(*base.Module, int32)

//go:linkname Fn23162 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23162
func Fn23162(*base.Module, int32)

//go:linkname Fn23231 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23231
func Fn23231(*base.Module, int32, int32, int32) int32

//go:linkname Fn23255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23255
func Fn23255(*base.Module, int32)

//go:linkname Fn23363 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23363
func Fn23363(*base.Module, int32, int32) int32

//go:linkname Fn23385 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn23385
func Fn23385(*base.Module, int32, int32, int32, int32)

//go:linkname Fn23468 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23468
func Fn23468(*base.Module, int32, int32, int32)

//go:linkname Fn23477 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23477
func Fn23477(*base.Module, int32, int32, int32)

//go:linkname Fn23478 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23478
func Fn23478(*base.Module, int32, int32) int32

//go:linkname Fn23883 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23883
func Fn23883(*base.Module, int32, int32) int32

//go:linkname Fn23947 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn23947
func Fn23947(*base.Module, int32, int32)

//go:linkname Fn24000 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24000
func Fn24000(*base.Module, int32)

//go:linkname Fn24021 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24021
func Fn24021(*base.Module, int32)

//go:linkname Fn24045 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24045
func Fn24045(*base.Module, int32, int32)

//go:linkname Fn24090 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24090
func Fn24090(*base.Module, int32)

//go:linkname Fn24094 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn24094
func Fn24094(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24113 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn24113
func Fn24113(*base.Module, int32, int32, int32)

//go:linkname Fn24149 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24149
func Fn24149(*base.Module, int32, int32)

//go:linkname Fn24151 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn24151
func Fn24151(*base.Module, int32, int32)

//go:linkname Fn24153 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24153
func Fn24153(*base.Module, int32, int32)

//go:linkname Fn24161 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24161
func Fn24161(*base.Module, int32, int32, int32)

//go:linkname Fn24178 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn24178
func Fn24178(*base.Module, int32, int32, int32)

//go:linkname Fn24181 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24181
func Fn24181(*base.Module, int32, int32, int32)

//go:linkname Fn24267 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24267
func Fn24267(*base.Module, int32, int32) int32

//go:linkname Fn24275 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24275
func Fn24275(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24358 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn24358
func Fn24358(*base.Module, int32, int32, int32)

//go:linkname Fn24455 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24455
func Fn24455(*base.Module, int32, int32, int32, int32)

//go:linkname Fn24745 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24745
func Fn24745(*base.Module, int32, int32)

//go:linkname Fn24747 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24747
func Fn24747(*base.Module, int32, int32)

//go:linkname Fn24774 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24774
func Fn24774(*base.Module, int32, int32)

//go:linkname Fn24775 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24775
func Fn24775(*base.Module, int32, int32, int32)

//go:linkname Fn24776 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24776
func Fn24776(*base.Module, int32, int32, int32)

//go:linkname Fn24824 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn24824
func Fn24824(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24828 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn24828
func Fn24828(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn24862 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24862
func Fn24862(*base.Module, int32) int32

//go:linkname Fn24906 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24906
func Fn24906(*base.Module, int32, int32)

//go:linkname Fn24995 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn24995
func Fn24995(*base.Module, int32, int32) int32

//go:linkname Fn25034 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25034
func Fn25034(*base.Module, int32)

//go:linkname Fn25036 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25036
func Fn25036(*base.Module, int32)

//go:linkname Fn25039 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25039
func Fn25039(*base.Module, int32)

//go:linkname Fn25082 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25082
func Fn25082(*base.Module, int32, int32)

//go:linkname Fn25088 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25088
func Fn25088(*base.Module, int32, int64) int32

//go:linkname Fn25157 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25157
func Fn25157(*base.Module, int32, int32) int32

//go:linkname Fn25164 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25164
func Fn25164(*base.Module, int32, int32)

//go:linkname Fn25173 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25173
func Fn25173(*base.Module, int32)

//go:linkname Fn25291 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn25291
func Fn25291(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25296 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn25296
func Fn25296(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25381 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25381
func Fn25381(*base.Module, int32, int32) int32

//go:linkname Fn25384 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn25384
func Fn25384(*base.Module, int32, int32, int32, int32)

//go:linkname Fn25432 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn25432
func Fn25432(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25578 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn25578
func Fn25578(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn25651 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25651
func Fn25651(*base.Module, int32) int32

//go:linkname Fn25664 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25664
func Fn25664(*base.Module, int32)

//go:linkname Fn25677 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25677
func Fn25677(*base.Module, int32) int32

//go:linkname Fn25684 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25684
func Fn25684(*base.Module, int32) int32

//go:linkname Fn25686 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25686
func Fn25686(*base.Module, int32) int32

//go:linkname Fn25717 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25717
func Fn25717(*base.Module, int32, int32) int32

//go:linkname Fn25726 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25726
func Fn25726(*base.Module, int32) int32

//go:linkname Fn25758 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn25758
func Fn25758(*base.Module, int32, int32, int32) int32

//go:linkname Fn25899 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25899
func Fn25899(*base.Module, int32) int32

//go:linkname Fn25909 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25909
func Fn25909(*base.Module, int32) int32

//go:linkname Fn25942 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn25942
func Fn25942(*base.Module, int32) int32

//go:linkname Fn25953 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn25953
func Fn25953(*base.Module, int32) int32

//go:linkname Fn26008 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26008
func Fn26008(*base.Module, int32) int32

//go:linkname Fn26059 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26059
func Fn26059(*base.Module, int32)

//go:linkname Fn26073 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26073
func Fn26073(*base.Module, int32) int32

//go:linkname Fn26093 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26093
func Fn26093(*base.Module, int32, int32) int32

//go:linkname Fn26211 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26211
func Fn26211(*base.Module, int32, int32)

//go:linkname Fn26233 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26233
func Fn26233(*base.Module, int32, int32) int32

//go:linkname Fn26240 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26240
func Fn26240(*base.Module, int32)

//go:linkname Fn26247 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26247
func Fn26247(*base.Module, int32)

//go:linkname Fn26250 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26250
func Fn26250(*base.Module, int32, int32)

//go:linkname Fn26252 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26252
func Fn26252(*base.Module, int32, int32)

//go:linkname Fn26254 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26254
func Fn26254(*base.Module, int32, int32, int32) int32

//go:linkname Fn26269 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn26269
func Fn26269(*base.Module, int32, int32)

//go:linkname Fn26289 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26289
func Fn26289(*base.Module, int32)

//go:linkname Fn26290 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26290
func Fn26290(*base.Module, int32)

//go:linkname Fn26291 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26291
func Fn26291(*base.Module, int32)

//go:linkname Fn26294 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26294
func Fn26294(*base.Module, int32, int32, int32) int32

//go:linkname Fn26295 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26295
func Fn26295(*base.Module, int32, int32, int32)

//go:linkname Fn26296 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26296
func Fn26296(*base.Module, int32, int32)

//go:linkname Fn26301 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26301
func Fn26301(*base.Module, int32, int32)

//go:linkname Fn26302 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26302
func Fn26302(*base.Module, int32, int32, int32)

//go:linkname Fn26305 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26305
func Fn26305(*base.Module, int32)

//go:linkname Fn26340 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26340
func Fn26340(*base.Module, int32, int32, int32)

//go:linkname Fn26341 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26341
func Fn26341(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26364 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn26364
func Fn26364(*base.Module, float64, int32, int32) int32

//go:linkname Fn26448 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26448
func Fn26448(*base.Module, int32, int64, int32, int32, int32, int32) int32

//go:linkname Fn26453 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26453
func Fn26453(*base.Module, int32, int64, int32, int32, int32, int32) int32

//go:linkname Fn26479 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26479
func Fn26479(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn26480 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26480
func Fn26480(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn26515 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26515
func Fn26515(*base.Module, int32, int32, int64, int32, int32)

//go:linkname Fn26548 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26548
func Fn26548(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn26569 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26569
func Fn26569(*base.Module, int32)

//go:linkname Fn26577 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26577
func Fn26577(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26579 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn26579
func Fn26579(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn26612 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26612
func Fn26612(*base.Module, int32) int64

//go:linkname Fn26613 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26613
func Fn26613(*base.Module, int32, int32) int32

//go:linkname Fn26614 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26614
func Fn26614(*base.Module, int32, int32) int32

//go:linkname Fn26615 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26615
func Fn26615(*base.Module, int64, int32) int32

//go:linkname Fn26616 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26616
func Fn26616(*base.Module, int32, int32) int32

//go:linkname Fn26617 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26617
func Fn26617(*base.Module, int64, int32) int32

//go:linkname Fn26620 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn26620
func Fn26620(*base.Module, float64, int32) int32

//go:linkname Fn26623 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26623
func Fn26623(*base.Module, int32, int32, int32)

//go:linkname Fn26624 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26624
func Fn26624(*base.Module, int32, int32, int32, int32)

//go:linkname Fn26625 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26625
func Fn26625(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn26628 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26628
func Fn26628(*base.Module, int32, int32)

//go:linkname Fn26629 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26629
func Fn26629(*base.Module, int32, int32, int32)

//go:linkname Fn26642 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26642
func Fn26642(*base.Module, int32, int32, int32)

//go:linkname Fn26652 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26652
func Fn26652(*base.Module, int32, int32, int32)

//go:linkname Fn26653 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26653
func Fn26653(*base.Module, int32, int32)

//go:linkname Fn26666 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26666
func Fn26666(*base.Module, int32)

//go:linkname Fn26668 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26668
func Fn26668(*base.Module, int32, int32) int32

//go:linkname Fn26669 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26669
func Fn26669(*base.Module, int32, int32) int32

//go:linkname Fn26679 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn26679
func Fn26679(*base.Module, int32, int32)

//go:linkname Fn26683 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26683
func Fn26683(*base.Module, int32) int32

//go:linkname Fn26746 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26746
func Fn26746(*base.Module, int32) int32

//go:linkname Fn26758 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26758
func Fn26758(*base.Module, int32)

//go:linkname Fn26763 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26763
func Fn26763(*base.Module, int32) int32

//go:linkname Fn26836 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26836
func Fn26836(*base.Module, int32)

//go:linkname Fn26837 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn26837
func Fn26837(*base.Module, int32, int32)

//go:linkname Fn26838 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26838
func Fn26838(*base.Module, int32)

//go:linkname Fn26840 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn26840
func Fn26840(*base.Module, int32, int32)

//go:linkname Fn26909 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26909
func Fn26909(*base.Module) int64

//go:linkname Fn26913 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn26913
func Fn26913(*base.Module, int32, int32) int32

//go:linkname Fn26925 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26925
func Fn26925(*base.Module, int32, int32) int64

//go:linkname Fn26956 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn26956
func Fn26956(*base.Module, int32, int32)

//go:linkname Fn26995 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn26995
func Fn26995(*base.Module) int32

//go:linkname Fn27117 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27117
func Fn27117(*base.Module, int32, int32) int32

//go:linkname Fn27136 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27136
func Fn27136(*base.Module, int32, int32) int32

//go:linkname Fn27233 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn27233
func Fn27233(*base.Module, int32, int32)

//go:linkname Fn27254 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27254
func Fn27254(*base.Module, int32, int32, int32) int32

//go:linkname Fn27259 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn27259
func Fn27259(*base.Module, int32, int32, int32) int32

//go:linkname Fn27441 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27441
func Fn27441(*base.Module, int32, int32) int32

//go:linkname Fn27489 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27489
func Fn27489(*base.Module, int32, int32) int32

//go:linkname Fn27816 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27816
func Fn27816(*base.Module, int32, int32) int32

//go:linkname Fn27911 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn27911
func Fn27911(*base.Module, int32, int32) int32

//go:linkname Fn27919 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27919
func Fn27919(*base.Module, int32, int32) int32

//go:linkname Fn27921 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn27921
func Fn27921(*base.Module, int32, int32) int32

//go:linkname Fn28241 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28241
func Fn28241(*base.Module, int32)

//go:linkname Fn28252 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28252
func Fn28252(*base.Module, int32, int32, int32)

//go:linkname Fn28462 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28462
func Fn28462(*base.Module, int32, int32, int32)

//go:linkname Fn28479 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28479
func Fn28479(*base.Module, int32) int32

//go:linkname Fn28511 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28511
func Fn28511(*base.Module, int32)

//go:linkname Fn28522 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn28522
func Fn28522(*base.Module, int32)

//go:linkname Fn28541 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28541
func Fn28541(*base.Module, int32, int32)

//go:linkname Fn28553 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28553
func Fn28553(*base.Module, int32, int32) int32

//go:linkname Fn28569 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28569
func Fn28569(*base.Module, int32, int32)

//go:linkname Fn28570 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28570
func Fn28570(*base.Module, int32)

//go:linkname Fn28577 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28577
func Fn28577(*base.Module, int32) int32

//go:linkname Fn28656 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28656
func Fn28656(*base.Module, int32, int32)

//go:linkname Fn28725 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28725
func Fn28725(*base.Module, int32) int32

//go:linkname Fn28759 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28759
func Fn28759(*base.Module, int32, int32)

//go:linkname Fn28760 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28760
func Fn28760(*base.Module, int32)

//go:linkname Fn28775 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28775
func Fn28775(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn28794 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28794
func Fn28794(*base.Module, int32)

//go:linkname Fn28795 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28795
func Fn28795(*base.Module, int32, int32)

//go:linkname Fn28817 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28817
func Fn28817(*base.Module, int32, int32, int32, int32)

//go:linkname Fn28849 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28849
func Fn28849(*base.Module, int32)

//go:linkname Fn28853 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28853
func Fn28853(*base.Module, int32) int32

//go:linkname Fn28859 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28859
func Fn28859(*base.Module, int32) int32

//go:linkname Fn28864 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28864
func Fn28864(*base.Module, int32, int32, int32)

//go:linkname Fn28866 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn28866
func Fn28866(*base.Module, int32, int32, int32) int32

//go:linkname Fn28885 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28885
func Fn28885(*base.Module, int32, int32) int32

//go:linkname Fn28932 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28932
func Fn28932(*base.Module, int32, int32)

//go:linkname Fn28939 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28939
func Fn28939(*base.Module, int32, int32, int32) int32

//go:linkname Fn28955 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn28955
func Fn28955(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn28968 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn28968
func Fn28968(*base.Module, int32, int32, int32, int32)

//go:linkname Fn28971 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn28971
func Fn28971(*base.Module, int32, int32)

//go:linkname Fn29009 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn29009
func Fn29009(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29067 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29067
func Fn29067(*base.Module, int64, int32, int32) int64

//go:linkname Fn29103 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29103
func Fn29103(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn29104 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn29104
func Fn29104(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn29105 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29105
func Fn29105(*base.Module, int32) int32

//go:linkname Fn29108 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29108
func Fn29108(*base.Module) int32

//go:linkname Fn29131 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29131
func Fn29131(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29148 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29148
func Fn29148(*base.Module, int32)

//go:linkname Fn29155 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29155
func Fn29155(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29157 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29157
func Fn29157(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29201 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29201
func Fn29201(*base.Module, int32, int32)

//go:linkname Fn29221 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29221
func Fn29221(*base.Module, int32) int32

//go:linkname Fn29224 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29224
func Fn29224(*base.Module, int32, int32)

//go:linkname Fn29226 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29226
func Fn29226(*base.Module, int32)

//go:linkname Fn29229 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29229
func Fn29229(*base.Module, int32) int32

//go:linkname Fn29232 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29232
func Fn29232(*base.Module, int32)

//go:linkname Fn29235 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29235
func Fn29235(*base.Module, int32) int32

//go:linkname Fn29255 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29255
func Fn29255(*base.Module, int32, int32) int32

//go:linkname Fn29282 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29282
func Fn29282(*base.Module, int32) int32

//go:linkname Fn29283 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29283
func Fn29283(*base.Module, int32) int32

//go:linkname Fn29285 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29285
func Fn29285(*base.Module, int32) int32

//go:linkname Fn29286 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29286
func Fn29286(*base.Module, int32) int32

//go:linkname Fn29287 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29287
func Fn29287(*base.Module, int32) int32

//go:linkname Fn29290 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29290
func Fn29290(*base.Module, int32) int32

//go:linkname Fn29291 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29291
func Fn29291(*base.Module, int32) int32

//go:linkname Fn29292 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29292
func Fn29292(*base.Module, int32) int32

//go:linkname Fn29293 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn29293
func Fn29293(*base.Module, int32, int32)

//go:linkname Fn29303 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29303
func Fn29303(*base.Module, int32)

//go:linkname Fn29376 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29376
func Fn29376(*base.Module, int32, int32) int32

//go:linkname Fn29448 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29448
func Fn29448(*base.Module, int32, int32)

//go:linkname Fn29449 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29449
func Fn29449(*base.Module, int32, int32) int32

//go:linkname Fn29453 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29453
func Fn29453(*base.Module, int32, int32, int32)

//go:linkname Fn29484 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29484
func Fn29484(*base.Module, int32, int32)

//go:linkname Fn29504 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29504
func Fn29504(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29507 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn29507
func Fn29507(*base.Module, int32, int32, int32)

//go:linkname Fn29509 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29509
func Fn29509(*base.Module, int32, int32)

//go:linkname Fn29568 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn29568
func Fn29568(*base.Module, int32, int32, int32)

//go:linkname Fn29609 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29609
func Fn29609(*base.Module, int32, int32, int32) int32

//go:linkname Fn29627 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29627
func Fn29627(*base.Module, int32)

//go:linkname Fn29663 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29663
func Fn29663(*base.Module, int32, int32, int32)

//go:linkname Fn29666 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29666
func Fn29666(*base.Module, int32, int32)

//go:linkname Fn29668 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29668
func Fn29668(*base.Module, int32) int32

//go:linkname Fn29672 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29672
func Fn29672(*base.Module, int32) int32

//go:linkname Fn29682 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29682
func Fn29682(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn29686 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29686
func Fn29686(*base.Module, int32, int32) int32

//go:linkname Fn29707 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29707
func Fn29707(*base.Module, int32) int64

//go:linkname Fn29725 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29725
func Fn29725(*base.Module, int32, int32, int32, int32)

//go:linkname Fn29760 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29760
func Fn29760(*base.Module, int32)

//go:linkname Fn29787 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29787
func Fn29787(*base.Module, int32) int32

//go:linkname Fn29800 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn29800
func Fn29800(*base.Module, int32)

//go:linkname Fn29882 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29882
func Fn29882(*base.Module, int32, int32, int32)

//go:linkname Fn29936 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn29936
func Fn29936(*base.Module, int32) int32

//go:linkname Fn29941 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29941
func Fn29941(*base.Module, int32) int32

//go:linkname Fn29967 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29967
func Fn29967(*base.Module, int32) int32

//go:linkname Fn29975 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn29975
func Fn29975(*base.Module, int32) int32

//go:linkname Fn30065 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30065
func Fn30065(*base.Module, int32, int32) int32

//go:linkname Fn30108 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30108
func Fn30108(*base.Module, int32, int32) int32

//go:linkname Fn30126 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30126
func Fn30126(*base.Module, int32, int32, int32) int32

//go:linkname Fn30127 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30127
func Fn30127(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30129 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30129
func Fn30129(*base.Module, int32, int32, int32)

//go:linkname Fn30131 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30131
func Fn30131(*base.Module, int32) int32

//go:linkname Fn30133 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30133
func Fn30133(*base.Module, int32)

//go:linkname Fn30164 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30164
func Fn30164(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30174 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30174
func Fn30174(*base.Module, int32) int32

//go:linkname Fn30179 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn30179
func Fn30179(*base.Module, int32, int32, int32) int32

//go:linkname Fn30180 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30180
func Fn30180(*base.Module, int32, int32) int32

//go:linkname Fn30182 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30182
func Fn30182(*base.Module) int32

//go:linkname Fn30184 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30184
func Fn30184(*base.Module, int32) int32

//go:linkname Fn30188 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30188
func Fn30188(*base.Module, int32)

//go:linkname Fn30191 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30191
func Fn30191(*base.Module, int32, int32) int32

//go:linkname Fn30202 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn30202
func Fn30202(*base.Module, int32, int32)

//go:linkname Fn30228 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30228
func Fn30228(*base.Module, int32, int32)

//go:linkname Fn30241 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30241
func Fn30241(*base.Module, int32) int32

//go:linkname Fn30248 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30248
func Fn30248(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30297 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30297
func Fn30297(*base.Module, int32, int32) int32

//go:linkname Fn30303 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30303
func Fn30303(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30310 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn30310
func Fn30310(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30312 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn30312
func Fn30312(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30315 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30315
func Fn30315(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30330 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30330
func Fn30330(*base.Module, int32) int32

//go:linkname Fn30336 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30336
func Fn30336(*base.Module, int32) int32

//go:linkname Fn30351 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30351
func Fn30351(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30394 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30394
func Fn30394(*base.Module, int32) int32

//go:linkname Fn30401 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30401
func Fn30401(*base.Module, int32) int32

//go:linkname Fn30407 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30407
func Fn30407(*base.Module, int32)

//go:linkname Fn30418 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30418
func Fn30418(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30435 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30435
func Fn30435(*base.Module, int32, int32)

//go:linkname Fn30437 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30437
func Fn30437(*base.Module, int32, int32) int32

//go:linkname Fn30440 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30440
func Fn30440(*base.Module, int32, int32) int32

//go:linkname Fn30471 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30471
func Fn30471(*base.Module, int32)

//go:linkname Fn30478 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30478
func Fn30478(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn30496 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30496
func Fn30496(*base.Module, int32) int32

//go:linkname Fn30497 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30497
func Fn30497(*base.Module, int32) int32

//go:linkname Fn30569 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30569
func Fn30569(*base.Module, int32)

//go:linkname Fn30571 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30571
func Fn30571(*base.Module, int32) int32

//go:linkname Fn30579 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30579
func Fn30579(*base.Module, int32) int32

//go:linkname Fn30586 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30586
func Fn30586(*base.Module, int32, int32, int32) int32

//go:linkname Fn30587 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30587
func Fn30587(*base.Module, int32, int32) int32

//go:linkname Fn30588 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30588
func Fn30588(*base.Module, int32, int32, int32)

//go:linkname Fn30589 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30589
func Fn30589(*base.Module, int32, int32)

//go:linkname Fn30593 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30593
func Fn30593(*base.Module, int32) int32

//go:linkname Fn30613 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30613
func Fn30613(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn30617 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30617
func Fn30617(*base.Module, int32, int32)

//go:linkname Fn30650 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30650
func Fn30650(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30659 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30659
func Fn30659(*base.Module, int32, int32) int32

//go:linkname Fn30662 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30662
func Fn30662(*base.Module, int32) int32

//go:linkname Fn30673 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30673
func Fn30673(*base.Module, int32, int32) int32

//go:linkname Fn30676 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30676
func Fn30676(*base.Module, int32, int32, int32, int32)

//go:linkname Fn30679 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30679
func Fn30679(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30693 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30693
func Fn30693(*base.Module, int32) int32

//go:linkname Fn30743 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30743
func Fn30743(*base.Module, int32, int32)

//go:linkname Fn30754 github.com/tyzerrr/spanneranalyzerwasm2go/p2.Fn30754
func Fn30754(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30816 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30816
func Fn30816(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn30826 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn30826
func Fn30826(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn30834 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30834
func Fn30834(*base.Module, int32, int32, int32)

//go:linkname Fn30838 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn30838
func Fn30838(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn30852 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30852
func Fn30852(*base.Module, int32) int32

//go:linkname Fn30853 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30853
func Fn30853(*base.Module, int32)

//go:linkname Fn30863 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30863
func Fn30863(*base.Module, int32, int32) int32

//go:linkname Fn30885 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn30885
func Fn30885(*base.Module, int32, int32, int32, int32)

//go:linkname Fn30899 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30899
func Fn30899(*base.Module, int32, int32, int32)

//go:linkname Fn30900 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30900
func Fn30900(*base.Module, int32, int32, int32)

//go:linkname Fn30904 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30904
func Fn30904(*base.Module, int32, int32, int32)

//go:linkname Fn30905 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30905
func Fn30905(*base.Module, int32, int32, int32)

//go:linkname Fn30906 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30906
func Fn30906(*base.Module, int32, int32) int32

//go:linkname Fn30907 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn30907
func Fn30907(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn30908 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30908
func Fn30908(*base.Module, int32, int32, int32) int32

//go:linkname Fn30910 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30910
func Fn30910(*base.Module, int32, int32)

//go:linkname Fn30916 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30916
func Fn30916(*base.Module, int32, int32)

//go:linkname Fn30922 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30922
func Fn30922(*base.Module, int32, int32, int32)

//go:linkname Fn30927 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30927
func Fn30927(*base.Module, int32, int32, int32)

//go:linkname Fn30942 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30942
func Fn30942(*base.Module, int32) int32

//go:linkname Fn30961 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30961
func Fn30961(*base.Module, int32)

//go:linkname Fn30968 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30968
func Fn30968(*base.Module, int32, int32)

//go:linkname Fn30969 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30969
func Fn30969(*base.Module, int32, int32)

//go:linkname Fn30970 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30970
func Fn30970(*base.Module, int32, int32) int32

//go:linkname Fn30971 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30971
func Fn30971(*base.Module, int32, int64)

//go:linkname Fn30972 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30972
func Fn30972(*base.Module, int32, int64)

//go:linkname Fn30973 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30973
func Fn30973(*base.Module, int32, float64)

//go:linkname Fn30975 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn30975
func Fn30975(*base.Module, int32, int32)

//go:linkname Fn30987 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn30987
func Fn30987(*base.Module, int32)

//go:linkname Fn30994 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn30994
func Fn30994(*base.Module, int32) int32

//go:linkname Fn31022 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31022
func Fn31022(*base.Module, int32, int32) int32

//go:linkname Fn31032 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31032
func Fn31032(*base.Module, int32, int32) int32

//go:linkname Fn31052 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31052
func Fn31052(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31068 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31068
func Fn31068(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31084 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31084
func Fn31084(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31098 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31098
func Fn31098(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31146 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31146
func Fn31146(*base.Module, int32) int32

//go:linkname Fn31148 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31148
func Fn31148(*base.Module, int32) int32

//go:linkname Fn31150 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31150
func Fn31150(*base.Module, int32)

//go:linkname Fn31244 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31244
func Fn31244(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31257 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31257
func Fn31257(*base.Module, int32) int32

//go:linkname Fn31262 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31262
func Fn31262(*base.Module, int32, int32) int32

//go:linkname Fn31263 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31263
func Fn31263(*base.Module, int32, int32) int32

//go:linkname Fn31271 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31271
func Fn31271(*base.Module)

//go:linkname Fn31279 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31279
func Fn31279(*base.Module, int32, int32) int32

//go:linkname Fn31284 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31284
func Fn31284(*base.Module, int32, int32, int32) int32

//go:linkname Fn31291 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31291
func Fn31291(*base.Module, int32, int32) int32

//go:linkname Fn31292 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31292
func Fn31292(*base.Module, int32)

//go:linkname Fn31296 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31296
func Fn31296(*base.Module) int32

//go:linkname Fn31302 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31302
func Fn31302(*base.Module, float64, float64) float64

//go:linkname Fn31303 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31303
func Fn31303(*base.Module, float64, int32) int32

//go:linkname Fn31304 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31304
func Fn31304(*base.Module, float64, float64, int32) float64

//go:linkname Fn31311 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31311
func Fn31311(*base.Module, float64) float64

//go:linkname Fn31312 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31312
func Fn31312(*base.Module, float64) float64

//go:linkname Fn31326 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31326
func Fn31326(*base.Module, float64, int32) float64

//go:linkname Fn31337 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31337
func Fn31337(*base.Module, int32) int32

//go:linkname Fn31340 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31340
func Fn31340(*base.Module, int32) int32

//go:linkname Fn31351 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31351
func Fn31351(*base.Module, int32, int32)

//go:linkname Fn31359 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31359
func Fn31359(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31370 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31370
func Fn31370(*base.Module, int32, int64)

//go:linkname Fn31372 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31372
func Fn31372(*base.Module, int32, int32, int32, int64) int64

//go:linkname Fn31377 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31377
func Fn31377(*base.Module, int32, int32, int32) int32

//go:linkname Fn31378 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31378
func Fn31378(*base.Module, int32, int32, int32) int32

//go:linkname Fn31380 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31380
func Fn31380(*base.Module, int32, int32) int32

//go:linkname Fn31381 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31381
func Fn31381(*base.Module, int32, int32) int32

//go:linkname Fn31382 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31382
func Fn31382(*base.Module, int32, int32) int32

//go:linkname Fn31383 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31383
func Fn31383(*base.Module, int32) int32

//go:linkname Fn31391 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31391
func Fn31391(*base.Module, int32) int32

//go:linkname Fn31393 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31393
func Fn31393(*base.Module, int32, int32, int32) int32

//go:linkname Fn31398 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31398
func Fn31398(*base.Module, int32, int32, int32) float64

//go:linkname Fn31403 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31403
func Fn31403(*base.Module, int32) int32

//go:linkname Fn31404 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31404
func Fn31404(*base.Module, int32)

//go:linkname Fn31405 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31405
func Fn31405(*base.Module, int32, int32) int32

//go:linkname Fn31425 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31425
func Fn31425(*base.Module, int32, int64, int64, int32)

//go:linkname Fn31427 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31427
func Fn31427(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn31431 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31431
func Fn31431(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31432 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31432
func Fn31432(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31436 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31436
func Fn31436(*base.Module, int32, int32)

//go:linkname Fn31437 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31437
func Fn31437(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31438 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31438
func Fn31438(*base.Module, int32, int32) int32

//go:linkname Fn31439 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31439
func Fn31439(*base.Module, int32, int32) int32

//go:linkname Fn31441 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31441
func Fn31441(*base.Module, int32, int32) int32

//go:linkname Fn31449 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31449
func Fn31449(*base.Module, int32, int32)

//go:linkname Fn31450 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn31450
func Fn31450(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31465 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31465
func Fn31465(*base.Module, int32, int32) int32

//go:linkname Fn31470 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31470
func Fn31470(*base.Module, int32, int32) int32

//go:linkname Fn31471 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31471
func Fn31471(*base.Module, int32, int32) int32

//go:linkname Fn31472 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31472
func Fn31472(*base.Module, int32, int32, int32) int32

//go:linkname Fn31475 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31475
func Fn31475(*base.Module, int32, int32) int32

//go:linkname Fn31482 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31482
func Fn31482(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31486 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31486
func Fn31486(*base.Module, int32, int32, int32) int32

//go:linkname Fn31493 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31493
func Fn31493(*base.Module, int32, int32, int32)

//go:linkname Fn31494 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31494
func Fn31494(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31495 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31495
func Fn31495(*base.Module, int32, int32, int32)

//go:linkname Fn31496 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31496
func Fn31496(*base.Module, int32, int32) int32

//go:linkname Fn31498 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31498
func Fn31498(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31499 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31499
func Fn31499(*base.Module, int32, int32) int32

//go:linkname Fn31503 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31503
func Fn31503(*base.Module, int32, int32)

//go:linkname Fn31512 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31512
func Fn31512(*base.Module, int32, int32) int32

//go:linkname Fn31515 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31515
func Fn31515(*base.Module, int32, int32, int32)

//go:linkname Fn31516 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31516
func Fn31516(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31522 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31522
func Fn31522(*base.Module, int32, int32)

//go:linkname Fn31523 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31523
func Fn31523(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31527 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31527
func Fn31527(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31529 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31529
func Fn31529(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31530 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31530
func Fn31530(*base.Module, int32, int32, int32)

//go:linkname Fn31539 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31539
func Fn31539(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31547 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31547
func Fn31547(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31548 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31548
func Fn31548(*base.Module, int32, int32, int32) int32

//go:linkname Fn31549 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31549
func Fn31549(*base.Module, int32, int32, int32) int32

//go:linkname Fn31554 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31554
func Fn31554(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31556 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31556
func Fn31556(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31589 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31589
func Fn31589(*base.Module, int32, int32)

//go:linkname Fn31593 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31593
func Fn31593(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31597 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31597
func Fn31597(*base.Module, int32, int32, int32)

//go:linkname Fn31602 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31602
func Fn31602(*base.Module, int32, int32, int32) int32

//go:linkname Fn31603 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31603
func Fn31603(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31617 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31617
func Fn31617(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn31624 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31624
func Fn31624(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31626 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31626
func Fn31626(*base.Module, int32, int32)

//go:linkname Fn31635 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31635
func Fn31635(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31636 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31636
func Fn31636(*base.Module, int32, int32, int32)

//go:linkname Fn31639 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31639
func Fn31639(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31641 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31641
func Fn31641(*base.Module, int32, int32) int32

//go:linkname Fn31642 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31642
func Fn31642(*base.Module, int32, int32) int32

//go:linkname Fn31644 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31644
func Fn31644(*base.Module, int32, int32) int32

//go:linkname Fn31648 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31648
func Fn31648(*base.Module, int32, int32, int32)

//go:linkname Fn31650 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31650
func Fn31650(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31651 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31651
func Fn31651(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31656 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31656
func Fn31656(*base.Module, int32, int32, int32, int32, int32) int64

//go:linkname Fn31659 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31659
func Fn31659(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31664 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31664
func Fn31664(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31668 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31668
func Fn31668(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31669 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31669
func Fn31669(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31672 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31672
func Fn31672(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31673 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31673
func Fn31673(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31674 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31674
func Fn31674(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31675 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31675
func Fn31675(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31676 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31676
func Fn31676(*base.Module, int32, int32, int32, int64, int32, int64, int32, int64) int32

//go:linkname Fn31682 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31682
func Fn31682(*base.Module, int32, int32, int32) int32

//go:linkname Fn31683 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31683
func Fn31683(*base.Module, int32, int32, int32) int32

//go:linkname Fn31684 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31684
func Fn31684(*base.Module, int32, int32, int32) int32

//go:linkname Fn31685 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31685
func Fn31685(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31692 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31692
func Fn31692(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31693 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31693
func Fn31693(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31695 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31695
func Fn31695(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31701 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31701
func Fn31701(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31702 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31702
func Fn31702(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31703 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31703
func Fn31703(*base.Module, int32, int32)

//go:linkname Fn31705 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31705
func Fn31705(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31706 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn31706
func Fn31706(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31707 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31707
func Fn31707(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31717 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31717
func Fn31717(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn31718 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31718
func Fn31718(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn31719 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn31719
func Fn31719(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31726 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31726
func Fn31726(*base.Module, int32, int32) int32

//go:linkname Fn31728 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31728
func Fn31728(*base.Module, int32, int32) int32

//go:linkname Fn31729 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31729
func Fn31729(*base.Module, int32, int32) int32

//go:linkname Fn31730 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31730
func Fn31730(*base.Module, int32, int32) int32

//go:linkname Fn31737 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31737
func Fn31737(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31743 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31743
func Fn31743(*base.Module, int32, int32, int32) int32

//go:linkname Fn31744 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31744
func Fn31744(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31749 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31749
func Fn31749(*base.Module, int32, int32, int32)

//go:linkname Fn31755 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31755
func Fn31755(*base.Module, int32, int32, int32) int32

//go:linkname Fn31763 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31763
func Fn31763(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31764 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31764
func Fn31764(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31773 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31773
func Fn31773(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31779 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31779
func Fn31779(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31781 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31781
func Fn31781(*base.Module, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31784 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31784
func Fn31784(*base.Module, int32, int32, int32, int64, int32, int32)

//go:linkname Fn31785 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31785
func Fn31785(*base.Module, int32, int32, int32)

//go:linkname Fn31795 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31795
func Fn31795(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31797 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31797
func Fn31797(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31799 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31799
func Fn31799(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31800 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31800
func Fn31800(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31801 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31801
func Fn31801(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31802 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31802
func Fn31802(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn31803 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31803
func Fn31803(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31805 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31805
func Fn31805(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31806 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31806
func Fn31806(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31807 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31807
func Fn31807(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31808 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31808
func Fn31808(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31810 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31810
func Fn31810(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31814 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31814
func Fn31814(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31817 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31817
func Fn31817(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31818 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31818
func Fn31818(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31820 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31820
func Fn31820(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31824 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31824
func Fn31824(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31825 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31825
func Fn31825(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31826 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31826
func Fn31826(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31828 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31828
func Fn31828(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31831 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31831
func Fn31831(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31832 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31832
func Fn31832(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31834 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31834
func Fn31834(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31835 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31835
func Fn31835(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31836 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31836
func Fn31836(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31837 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31837
func Fn31837(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31839 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31839
func Fn31839(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31840 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31840
func Fn31840(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31841 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31841
func Fn31841(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31848 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31848
func Fn31848(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31853 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31853
func Fn31853(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31862 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31862
func Fn31862(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31863 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31863
func Fn31863(*base.Module, int32, int32, int32, int32, int64)

//go:linkname Fn31864 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31864
func Fn31864(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31866 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31866
func Fn31866(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31867 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31867
func Fn31867(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31872 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31872
func Fn31872(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31873 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31873
func Fn31873(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31875 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31875
func Fn31875(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31876 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31876
func Fn31876(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31878 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31878
func Fn31878(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31880 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31880
func Fn31880(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31881 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31881
func Fn31881(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31882 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31882
func Fn31882(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31885 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31885
func Fn31885(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31888 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31888
func Fn31888(*base.Module, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31901 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31901
func Fn31901(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31903 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31903
func Fn31903(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31904 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31904
func Fn31904(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31905 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31905
func Fn31905(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31906 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31906
func Fn31906(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31907 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31907
func Fn31907(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31909 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31909
func Fn31909(*base.Module, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31910 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31910
func Fn31910(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31912 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31912
func Fn31912(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31913 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31913
func Fn31913(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31918 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31918
func Fn31918(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31926 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31926
func Fn31926(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31927 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31927
func Fn31927(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31932 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31932
func Fn31932(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31934 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31934
func Fn31934(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn31938 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31938
func Fn31938(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31939 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn31939
func Fn31939(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31941 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31941
func Fn31941(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31942 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31942
func Fn31942(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31943 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31943
func Fn31943(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31945 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31945
func Fn31945(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int64)

//go:linkname Fn31946 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31946
func Fn31946(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31948 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31948
func Fn31948(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn31949 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31949
func Fn31949(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31950 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31950
func Fn31950(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31952 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31952
func Fn31952(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31953 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31953
func Fn31953(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31954 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31954
func Fn31954(*base.Module, int32, int32, int32) int32

//go:linkname Fn31955 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31955
func Fn31955(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31957 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31957
func Fn31957(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31958 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31958
func Fn31958(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31959 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31959
func Fn31959(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31960 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn31960
func Fn31960(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31961 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31961
func Fn31961(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31963 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31963
func Fn31963(*base.Module, int32, int32) int32

//go:linkname Fn31964 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31964
func Fn31964(*base.Module, int32, int32, int32) int32

//go:linkname Fn31965 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31965
func Fn31965(*base.Module, int32, int32) int32

//go:linkname Fn31966 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31966
func Fn31966(*base.Module, int32, int32, int32) int32

//go:linkname Fn31968 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31968
func Fn31968(*base.Module, int32, int32) int32

//go:linkname Fn31969 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31969
func Fn31969(*base.Module, int32, int32) int32

//go:linkname Fn31970 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31970
func Fn31970(*base.Module, int32, int32, int32)

//go:linkname Fn31972 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31972
func Fn31972(*base.Module, int32, int32) int32

//go:linkname Fn31973 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31973
func Fn31973(*base.Module, int32, int32) int32

//go:linkname Fn31974 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31974
func Fn31974(*base.Module, int32, int32) int32

//go:linkname Fn31975 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31975
func Fn31975(*base.Module, int32, int32, int32)

//go:linkname Fn31978 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31978
func Fn31978(*base.Module, int32, int32) int32

//go:linkname Fn31979 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31979
func Fn31979(*base.Module, int32, int32) int32

//go:linkname Fn31980 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31980
func Fn31980(*base.Module, int32, int32, int32)

//go:linkname Fn31981 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31981
func Fn31981(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn31987 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31987
func Fn31987(*base.Module, int32, int32, int32) int32

//go:linkname Fn31990 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn31990
func Fn31990(*base.Module, int32, int32, int32, int32)

//go:linkname Fn31991 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31991
func Fn31991(*base.Module, int32, int32, int32)

//go:linkname Fn31993 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn31993
func Fn31993(*base.Module, int32, int32, int32) int32

//go:linkname Fn32003 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32003
func Fn32003(*base.Module, int32, int32, int32, int32, int32, int32) int64

//go:linkname Fn32004 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32004
func Fn32004(*base.Module, int32, int32, int32) int32

//go:linkname Fn32008 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn32008
func Fn32008(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32011 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn32011
func Fn32011(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32013 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32013
func Fn32013(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32016 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32016
func Fn32016(*base.Module, int32, int32, int32) int32

//go:linkname Fn32019 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32019
func Fn32019(*base.Module, int32, int32, int32) int64

//go:linkname Fn32026 github.com/tyzerrr/spanneranalyzerwasm2go/p4.Fn32026
func Fn32026(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32033 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32033
func Fn32033(*base.Module, int32, int32, int32) int32

//go:linkname Fn32041 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32041
func Fn32041(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32044 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32044
func Fn32044(*base.Module, int32, int32, int32)

//go:linkname Fn32045 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32045
func Fn32045(*base.Module, int32, int32, int32)

//go:linkname Fn32050 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32050
func Fn32050(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32055 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32055
func Fn32055(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32057 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32057
func Fn32057(*base.Module, int32, int32)

//go:linkname Fn32060 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32060
func Fn32060(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32061 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32061
func Fn32061(*base.Module, int32, int32, int32)

//go:linkname Fn32062 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32062
func Fn32062(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32064 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32064
func Fn32064(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32065 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32065
func Fn32065(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32071 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32071
func Fn32071(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32077 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32077
func Fn32077(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32078 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32078
func Fn32078(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32084 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32084
func Fn32084(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32085 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32085
func Fn32085(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32089 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32089
func Fn32089(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32090 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32090
func Fn32090(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32091 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32091
func Fn32091(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32098 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32098
func Fn32098(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32099 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32099
func Fn32099(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32102 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32102
func Fn32102(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32103 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32103
func Fn32103(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32104 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32104
func Fn32104(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32109 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32109
func Fn32109(*base.Module, int32, int32, int32) int32

//go:linkname Fn32110 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32110
func Fn32110(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32111 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32111
func Fn32111(*base.Module, int32, int32, int32)

//go:linkname Fn32115 github.com/tyzerrr/spanneranalyzerwasm2go/p5.Fn32115
func Fn32115(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32119 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32119
func Fn32119(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32120 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32120
func Fn32120(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32122 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32122
func Fn32122(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32125 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32125
func Fn32125(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32127 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32127
func Fn32127(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32147 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32147
func Fn32147(*base.Module, int32, int32) int32

//go:linkname Fn32148 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32148
func Fn32148(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32153 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32153
func Fn32153(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32155 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32155
func Fn32155(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32156 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32156
func Fn32156(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32157 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32157
func Fn32157(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32158 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32158
func Fn32158(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32159 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32159
func Fn32159(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32160 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32160
func Fn32160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32161 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32161
func Fn32161(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32162 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32162
func Fn32162(*base.Module, int32, int32, int32, int64, int32) int32

//go:linkname Fn32164 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32164
func Fn32164(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32166 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32166
func Fn32166(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32167 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32167
func Fn32167(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32168 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32168
func Fn32168(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32169 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32169
func Fn32169(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32170 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32170
func Fn32170(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32171 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32171
func Fn32171(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32172 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32172
func Fn32172(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32173 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32173
func Fn32173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32175 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32175
func Fn32175(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32178 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32178
func Fn32178(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32180 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32180
func Fn32180(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32181 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32181
func Fn32181(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32183 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32183
func Fn32183(*base.Module, int32, int32, int32, int32, int64, int32) int32

//go:linkname Fn32184 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32184
func Fn32184(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32185 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32185
func Fn32185(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32186 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32186
func Fn32186(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32187 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32187
func Fn32187(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32188 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32188
func Fn32188(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32189 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32189
func Fn32189(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32190 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32190
func Fn32190(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32191 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32191
func Fn32191(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32192 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32192
func Fn32192(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32193 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32193
func Fn32193(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32194 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32194
func Fn32194(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32195 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32195
func Fn32195(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32196 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32196
func Fn32196(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32197 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32197
func Fn32197(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32198 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32198
func Fn32198(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32199 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32199
func Fn32199(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32200 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32200
func Fn32200(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32201 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32201
func Fn32201(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32202 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32202
func Fn32202(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32204 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32204
func Fn32204(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32205 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32205
func Fn32205(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32206 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32206
func Fn32206(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32207 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32207
func Fn32207(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32208 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32208
func Fn32208(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32209 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32209
func Fn32209(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32210 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32210
func Fn32210(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32211 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32211
func Fn32211(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32212 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32212
func Fn32212(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32214 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32214
func Fn32214(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32215 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32215
func Fn32215(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32216 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32216
func Fn32216(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32217 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32217
func Fn32217(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32218 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32218
func Fn32218(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32219 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32219
func Fn32219(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32220 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32220
func Fn32220(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32221 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32221
func Fn32221(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32222 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32222
func Fn32222(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32223 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32223
func Fn32223(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32225 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32225
func Fn32225(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32227 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32227
func Fn32227(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32228 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32228
func Fn32228(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32229 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32229
func Fn32229(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32230 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32230
func Fn32230(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32232 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32232
func Fn32232(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32233 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32233
func Fn32233(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32234 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32234
func Fn32234(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32235 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32235
func Fn32235(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32236 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32236
func Fn32236(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn32237 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32237
func Fn32237(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32240 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32240
func Fn32240(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32246 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32246
func Fn32246(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32248 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32248
func Fn32248(*base.Module, int32, int32)

//go:linkname Fn32249 github.com/tyzerrr/spanneranalyzerwasm2go/p7.Fn32249
func Fn32249(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32250 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32250
func Fn32250(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn32252 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32252
func Fn32252(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32253 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32253
func Fn32253(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32259 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32259
func Fn32259(*base.Module, int32, int32, int32, int32)

//go:linkname Fn32261 github.com/tyzerrr/spanneranalyzerwasm2go/p9.Fn32261
func Fn32261(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32263 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32263
func Fn32263(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32264 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32264
func Fn32264(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32266 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn32266
func Fn32266(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32268 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn32268
func Fn32268(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32276 github.com/tyzerrr/spanneranalyzerwasm2go/p8.Fn32276
func Fn32276(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32281 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32281
func Fn32281(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn32285 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32285
func Fn32285(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn32293 github.com/tyzerrr/spanneranalyzerwasm2go/p6.Fn32293
func Fn32293(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn32296 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32296
func Fn32296(*base.Module, int32, int32, int32)

//go:linkname Fn32297 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32297
func Fn32297(*base.Module, int32, int32, int32)

//go:linkname Fn32299 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32299
func Fn32299(*base.Module, int32, int32) int32

//go:linkname Fn32302 github.com/tyzerrr/spanneranalyzerwasm2go/p10.Fn32302
func Fn32302(*base.Module, int32, int32, int32) int32
