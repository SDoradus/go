// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The operands of these are random. GNU as makes the same code.

#include "../../../../../runtime/textflag.h"

TEXT foo(SB), DUPOK|NOSPLIT, $0-8
	MOVL x+4(FP), R2                         // d0ae0852
	MOVL y-4(SP), R2                         // d0aefc52
	ADDB2 -100000(R9)(R7*1), R7              // 8047e96079feff57
	ADDB2 R6, 1000(R1)                       // 8056c1e803
	ADDB2 $127, R0                           // 808f7f50
	ADDB3 $-128, (R7), R10                   // 818f80675a
	ADDB3 (R5), R5, (R7)(R2*1)               // 8165554267
	ADDB3 R6, $-1, R0                        // 81568fff50
	SUBB2 R4, g                              // 82545b
	SUBB2 $-1, R5                            // 828fff55
	SUBB2 $-1, (R0)                          // 828fff60
	SUBB3 (SP), R9, R0                       // 836e5950
	SUBB3 $63, $1, (R9)                      // 833f0169
	SUBB3 $1, R6, R8                         // 83015658
	MULB2 (R3), (R7)(R12*1)                  // 84634c67
	MULB2 (R6), R8                           // 846658
	MULB2 $-1, R1                            // 848fff51
	MULB3 $63, $1, R9                        // 853f0159
	MULB3 R9, 127(R3), R1                    // 8559a37f51
	MULB3 $-5, 1(g), R5                      // 858ffbab0155
	DIVB2 144(SP), R10                       // 86ce90005a
	DIVB2 $63, (R1)                          // 863f61
	DIVB2 $5, R3                             // 860553
	DIVB3 $-1, (SP)(R10*1), R6               // 878fff4a6e56
	DIVB3 64(SP), R0, (R8)(g*1)              // 87ae40504b68
	DIVB3 R3, $63, (R4)(R5*1)                // 87533f4564
	BISB2 $100, R9                           // 888f6459
	BISB2 g, R1                              // 885b51
	BISB2 $63, R10                           // 883f5a
	BISB3 $64, R4, (SP)                      // 898f40546e
	BISB3 $1, (g), R8                        // 89016b58
	BISB3 g, (R2), R4                        // 895b6254
	BICB2 R4, (SP)(R6*1)                     // 8a54466e
	BICB2 (R7), 120(SP)                      // 8a67ae78
	BICB2 $63, g                             // 8a3f5b
	BICB3 $100, R4, R10                      // 8b8f64545a
	BICB3 R3, (R0)(R7*1), g                  // 8b5347605b
	BICB3 R10, R0, R8                        // 8b5a5058
	XORB2 1(R9), R8                          // 8ca90158
	XORB2 $127, R5                           // 8c8f7f55
	XORB2 $64, g                             // 8c8f405b
	XORB3 (R2), R0, 28(SP)(R1*1)             // 8d625041ae1c
	XORB3 R9, R10, (SP)                      // 8d595a6e
	XORB3 (R8)(R5*1), $64, (R3)              // 8d45688f4063
	MNEGB $64, R10                           // 8e8f405a
	MNEGB 1(R1), R4                          // 8ea10154
	MNEGB $-1, R6                            // 8e8fff56
	CASEB R8, R6, g                          // 8f58565b
	CASEB 48(SP), R0, -32768(R10)            // 8fae3050ca0080
	CASEB 132(SP), $1, R7                    // 8fce84000157
	MOVB 60(SP)(R9*1), R0                    // 9049ae3c50
	MOVB R2, R1                              // 905251
	MOVB (R9), R6                            // 906956
	CMPB $1, R9                              // 910159
	CMPB g, R7                               // 915b57
	CMPB R6, R6                              // 915656
	MCOMB R2, R4                             // 925254
	MCOMB R10, R9                            // 925a59
	MCOMB (R8)(R12*1), R1                    // 924c6851
	BITB R0, R6                              // 935056
	BITB $127, $64                           // 938f7f8f40
	BITB $-1, R3                             // 938fff53
	CLRB (SP)                                // 946e
	CLRB R10                                 // 945a
	CLRB R4                                  // 9454
	TSTB $63                                 // 953f
	TSTB (SP)                                // 956e
	TSTB R9                                  // 9559
	INCB R6                                  // 9656
	INCB R2                                  // 9652
	INCB R6                                  // 9656
	DECB (SP)(R13*1)                         // 974d6e
	DECB R8                                  // 9758
	DECB R3                                  // 9753
	ADDW2 (R10)(R3*2), R2                    // a0436a52
	ADDW2 $63, g                             // a03f5b
	ADDW2 $100, R2                           // a08f640052
	ADDW3 (SP), R6, R7                       // a16e5657
	ADDW3 R9, (R4)(g*2), R8                  // a1594b6458
	ADDW3 108(SP), $1, R2                    // a1ae6c0152
	SUBW2 $100, R0                           // a28f640050
	SUBW2 R5, R1                             // a25551
	SUBW2 $1000, (R13)                       // a28fe8036d
	SUBW3 $63, R1, R5                        // a33f5155
	SUBW3 $64, R2, 12(SP)(R5*2)              // a38f40005245ae0c
	SUBW3 $-1000, (R8), R10                  // a38f18fc685a
	MULW2 g, R7                              // a45b57
	MULW2 R7, (R13)                          // a4576d
	MULW2 $-128, R9                          // a48f80ff59
	MULW3 R10, $64, R6                       // a55a8f400056
	MULW3 $-5, $1, (R6)(R3*2)                // a58ffbff014366
	MULW3 R3, (g)(R2*2), R4                  // a553426b54
	DIVW2 $63, R4                            // a63f54
	DIVW2 R8, R4                             // a65854
	DIVW2 (R2), (R8)(R5*2)                   // a6624568
	DIVW3 $100, -32768(R9)(R13*2), R4        // a78f64004dc9008054
	DIVW3 R4, $100, R7                       // a7548f640057
	DIVW3 $100, $127, R8                     // a78f64008f7f0058
	BISW2 R6, R9                             // a85659
	BISW2 R7, 52(SP)                         // a857ae34
	BISW2 (SP), 127(R12)(R5*2)               // a86e45ac7f
	BISW3 $64, $127, (R4)(R1*2)              // a98f40008f7f004164
	BISW3 $127, R3, R5                       // a98f7f005355
	BISW3 g, R7, R4                          // a95b5754
	BICW2 R3, R0                             // aa5350
	BICW2 $1000, (R8)                        // aa8fe80368
	BICW2 (SP), R2                           // aa6e52
	BICW3 $64, $5, R4                        // ab8f40000554
	BICW3 (R12)(R10*2), (R8), R5             // ab4a6c6855
	BICW3 R1, $0, R7                         // ab510057
	XORW2 $-5, R7                            // ac8ffbff57
	XORW2 $-1, R6                            // ac8fffff56
	XORW2 R3, (SP)                           // ac536e
	XORW3 (R2), 156(SP), R10                 // ad62ce9c005a
	XORW3 $-128, (SP)(R12*2), R9             // ad8f80ff4c6e59
	XORW3 $0, R1, (R8)                       // ad005168
	MNEGW R0, R7                             // ae5057
	MNEGW 152(SP)(R1*2), -32768(R10)         // ae41ce9800ca0080
	MNEGW 36(SP)(R0*2), R10                  // ae40ae245a
	CASEW $1000, 32768(R10)(R9*2), $-1       // af8fe80349ea008000008fffff
	CASEW 124(SP), (SP), $-1                 // afae7c6e8fffff
	CASEW $-128, R2, $-5                     // af8f80ff528ffbff
	MOVW 52(SP)(R2*2), 127(R13)              // b042ae34ad7f
	MOVW R9, R4                              // b05954
	MOVW R2, R9                              // b05259
	CMPW $-1, R0                             // b18fffff50
	CMPW (R3), $-1000                        // b1638f18fc
	CMPW R6, -128(R8)(R7*2)                  // b15647a880
	MCOMW (R6)(R10*2), R2                    // b24a6652
	MCOMW R6, R3                             // b25653
	MCOMW R0, R0                             // b25050
	BITW R1, $127                            // b3518f7f00
	BITW R3, (SP)                            // b3536e
	BITW (SP), $-5                           // b36e8ffbff
	CLRW R10                                 // b45a
	CLRW -32769(R7)                          // b4e7ff7fffff
	CLRW R2                                  // b452
	TSTW $64                                 // b58f4000
	TSTW (R2)                                // b562
	TSTW (R9)(R0*2)                          // b54069
	INCW R8                                  // b658
	INCW (SP)                                // b66e
	INCW R8                                  // b658
	DECW R6                                  // b756
	DECW R3                                  // b753
	DECW R4                                  // b754
	ADDL2 $-70000, R8                        // c08f90eefeff58
	ADDL2 R5, (R9)                           // c05569
	ADDL2 R7, R3                             // c05753
	ADDL3 R3, $5, (R3)(R6*4)                 // c153054663
	ADDL3 (R7), (SP), R10                    // c1676e5a
	ADDL3 R7, (R13), R6                      // c1576d56
	SUBL2 R10, (R5)(R6*4)                    // c25a4665
	SUBL2 $1000, R4                          // c28fe803000054
	SUBL2 (R3), R6                           // c26356
	SUBL3 R5, $100, 32768(R9)                // c3558f64000000e900800000
	SUBL3 g, $5, 1(R0)(R4*4)                 // c35b0544a001
	SUBL3 R7, $-1000, R8                     // c3578f18fcffff58
	MULL2 $-1000, R0                         // c48f18fcffff50
	MULL2 $-5, R6                            // c48ffbffffff56
	MULL2 (R5), R10                          // c4655a
	MULL3 $-5, 100000(R10), R4               // c58ffbffffffeaa086010054
	MULL3 1(R7), (g), R4                     // c5a7016b54
	MULL3 $127, (SP), R2                     // c58f7f0000006e52
	DIVL2 R2, (R3)                           // c65263
	DIVL2 R8, (SP)                           // c6586e
	DIVL2 $1000, (R1)                        // c68fe803000061
	DIVL3 (R6), R10, R3                      // c7665a53
	DIVL3 R4, R0, R4                         // c7545054
	DIVL3 (R4), $5, R5                       // c7640555
	BISL2 R1, R4                             // c85154
	BISL2 $0, (R5)                           // c80065
	BISL2 R3, R8                             // c85358
	BISL3 $5, g, (R1)                        // c9055b61
	BISL3 R6, R9, R0                         // c9565950
	BISL3 -32768(R6), R6, R2                 // c9c600805652
	BICL2 R5, (R6)(R13*4)                    // ca554d66
	BICL2 $63, R4                            // ca3f54
	BICL2 -128(R4), R9                       // caa48059
	BICL3 (SP), (R1)(R6*4), R3               // cb6e466153
	BICL3 (R4)(R1*4), R2, R6                 // cb41645256
	BICL3 $70000, (SP), (R12)                // cb8f701101006e6c
	XORL2 $-128, (R6)                        // cc8f80ffffff66
	XORL2 (SP), R6                           // cc6e56
	XORL2 (R13), R5                          // cc6d55
	XORL3 (R4), -128(R9), R2                 // cd64a98052
	XORL3 $-5, (SP), (SP)                    // cd8ffbffffff6e6e
	XORL3 g, $-1, R3                         // cd5b8fffffffff53
	MNEGL -32769(R2)(R8*4), R6               // ce48e2ff7fffff56
	MNEGL R6, R10                            // ce565a
	MNEGL 116(SP), R2                        // ceae7452
	CASEL $-128, (SP)(g*4), R4               // cf8f80ffffff4b6e54
	CASEL $127, $-128, $127                  // cf8f7f0000008f80ffffff8f7f000000
	CASEL R9, R10, 136(SP)                   // cf595ace8800
	MOVL R0, R7                              // d05057
	MOVL 80(SP), g                           // d0ae505b
	MOVL 76(SP), g                           // d0ae4c5b
	CMPL (R9), (R3)                          // d16963
	CMPL $0, R2                              // d10052
	CMPL R10, $127                           // d15a8f7f000000
	MCOML $-5, (SP)(R4*4)                    // d28ffbffffff446e
	MCOML R3, R0                             // d25350
	MCOML R6, R3                             // d25653
	BITL $0, $0                              // d30000
	BITL R10, R9                             // d35a59
	BITL (R6), (R12)                         // d3666c
	CLRL (R7)                                // d467
	CLRL R6                                  // d456
	CLRL R8                                  // d458
	TSTL R10                                 // d55a
	TSTL R10                                 // d55a
	TSTL R6                                  // d556
	INCL (R12)                               // d66c
	INCL (R10)                               // d66a
	INCL R1                                  // d651
	DECL -32768(R0)(R13*4)                   // d74dc00080
	DECL g                                   // d75b
	DECL (R3)                                // d763
	MOVQ (R2)(R10*8), R7                     // 7d4a6257
	MOVQ (SP), R10                           // 7d6e5a
	MOVQ -100000(R4)(R3*8), R4               // 7d43e46079feff54
	CLRQ R7                                  // 7c57
	CLRQ R0                                  // 7c50
	CLRQ (SP)                                // 7c6e
	ADWC g, (R0)                             // d85b60
	ADWC R9, R7                              // d85957
	ADWC $70000, R1                          // d88f7011010051
	SBWC R4, g                               // d9545b
	SBWC (SP), R9                            // d96e59
	SBWC (R7)(R4*4), R2                      // d9446752
	ADAWI R4, R8                             // 585458
	ADAWI -1(R8), (R9)                       // 58a8ff69
	ADAWI R2, (g)                            // 58526b
	ASHL g, $-70000, -128(R3)                // 785b8f90eefeffa380
	ASHL R9, $5, R10                         // 7859055a
	ASHL $64, $63, R0                        // 788f403f50
	ASHQ $100, 140(SP)(R2*8), R0             // 798f6442ce8c0050
	ASHQ 4(SP), R10, (SP)(R3*8)              // 79ae045a436e
	ASHQ $100, (R10), (R9)                   // 798f646a69
	ROTL (R5), $1000, (SP)                   // 9c658fe80300006e
	ROTL 12(SP)(R8*1), R0, R8                // 9c48ae0c5058
	ROTL R6, (R13)(R2*4), (R13)              // 9c56426d6d
	EMUL (R3), 124(SP), $5, (R0)             // 7a63ae7c0560
	EMUL R7, R4, (R0)(R4*4), 44(SP)          // 7a57544460ae2c
	EMUL R4, R2, $127, R1                    // 7a54528f7f00000051
	EDIV $64, R8, R9, R6                     // 7b8f40000000585956
	EDIV 120(SP), R3, R5, 52(SP)             // 7bae785355ae34
	EDIV 84(SP), R2, (R5), (R0)(R8*4)        // 7bae5452654860
	CVTBL $100, g                            // 988f645b
	CVTBL $63, R6                            // 983f56
	CVTBL (R3)(g*1), R1                      // 984b6351
	CVTBW $64, R4                            // 998f4054
	CVTBW $1, 80(SP)                         // 9901ae50
	CVTBW (R6), 128(R3)                      // 9966c38000
	CVTWL $-5, (R9)                          // 328ffbff69
	CVTWL 1000(R6), R0                       // 32c6e80350
	CVTWL R10, R1                            // 325a51
	CVTWB $63, R3                            // 333f53
	CVTWB R2, R1                             // 335251
	CVTWB R2, 152(SP)                        // 3352ce9800
	CVTLB $-1000, (R5)                       // f68f18fcffff65
	CVTLB (R7), R0                           // f66750
	CVTLB (SP), R1                           // f66e51
	CVTLW $127, (SP)(R6*2)                   // f78f7f000000466e
	CVTLW R10, R8                            // f75a58
	CVTLW R4, R9                             // f75459
	MOVZBL g, (R7)                           // 9a5b67
	MOVZBL 16(SP), R2                        // 9aae1052
	MOVZBL $127, (SP)                        // 9a8f7f6e
	MOVZBW $64, (R0)                         // 9b8f4060
	MOVZBW $100, R8                          // 9b8f6458
	MOVZBW R8, (SP)(R13*2)                   // 9b584d6e
	MOVZWL R4, R4                            // 3c5454
	MOVZWL $1, R7                            // 3c0157
	MOVZWL 152(SP), R0                       // 3cce980050
	MOVAB 127(R2), R6                        // 9ea27f56
	MOVAB (R12), R4                          // 9e6c54
	MOVAB (R9), R9                           // 9e6959
	PUSHAB (R8)(R6*1)                        // 9f4668
	PUSHAB -32768(R8)                        // 9fc80080
	PUSHAB -32768(R7)                        // 9fc70080
	MOVAW (SP)(R5*2), R5                     // 3e456e55
	MOVAW (SP)(R6*2), (R12)(R5*4)            // 3e466e456c
	MOVAW (R2)(R0*2), R2                     // 3e406252
	PUSHAW 8(SP)                             // 3fae08
	PUSHAW (R12)                             // 3f6c
	PUSHAW (R0)                              // 3f60
	MOVAL -32768(R9)(R7*4), (SP)(R10*4)      // de47c900804a6e
	MOVAL (R0)(g*4), 1000(R2)                // de4b60c2e803
	MOVAL (R13), R9                          // de6d59
	PUSHAL (R7)                              // df67
	PUSHAL (R1)                              // df61
	PUSHAL (SP)                              // df6e
	MOVAQ (R7), 1000(R1)                     // 7e67c1e803
	MOVAQ -1(R8), R5                         // 7ea8ff55
	MOVAQ (R8), R1                           // 7e6851
	PUSHAQ (g)(R10*8)                        // 7f4a6b
	PUSHAQ -129(R6)                          // 7fc67fff
	PUSHAQ 100000(R0)                        // 7fe0a0860100
	PUSHL $0                                 // dd00
	PUSHL $70000                             // dd8f70110100
	PUSHL 48(SP)(R1*4)                       // dd41ae30
	EXTV $127, $-5, R10, R3                  // ee8f7f0000008ffb5a53
	EXTV (SP)(R1*4), R4, (R5), R2            // ee416e546552
	EXTV R4, g, (R1), R9                     // ee545b6159
	EXTZV (R12), $-5, R9, R3                 // ef6c8ffb5953
	EXTZV $0, (SP), R8, 44(SP)               // ef006e58ae2c
	EXTZV R10, (R6)(R5*1), R10, R8           // ef5a45665a58
	INSV R8, (SP), $-128, R1                 // f0586e8f8051
	INSV 1(R6)(R5*4), 148(SP)(g*4), (SP)(R10*1), (SP)(g*1) // f045a6014bce94004a6e4b6e
	INSV $63, $-128, R0, R9                  // f03f8f80ffffff5059
	CMPV R3, R1, R6, (R0)                    // ec53515660
	CMPV $100, (R7), (SP), g                 // ec8f64000000676e5b
	CMPV R5, $-128, (R6)(R9*1), g            // ec558f8049665b
	CMPZV (R12), (R3), (R13)(R2*1), (SP)     // ed6c63426d6e
	CMPZV $100, R2, R3, $100                 // ed8f6400000052538f64000000
	CMPZV R0, g, 128(R10)(R9*1), R0          // ed505b49ca800050
	FFS (R6)(R5*4), $64, 152(SP), (R3)       // ea45668f40ce980063
	FFS 156(SP), $0, R1, R5                  // eace9c00005155
	FFS R5, R3, R8, R6                       // ea55535856
	FFC 32768(R0), $1, R13, (SP)             // ebe000800000015d6e
	FFC (R5), g, R9, (g)                     // eb655b596b
	FFC (R0), $-128, -32768(R2), R2          // eb608f80c2008052
	MOVC3 92(SP), (R3), (R10)                // 28ae5c636a
	MOVC3 g, (g), (SP)                       // 285b6b6e
	MOVC3 (R6), 28(SP), (R9)                 // 2866ae1c69
	MOVC5 $0, (R2), (SP), (R0)(R13*2), 96(SP) // 2c00626e4d60ae60
	MOVC5 (R5), 120(SP), (R1)(g*1), (R3), (R13)(R8*1) // 2c65ae784b6163486d
	MOVC5 $0, (R12)(R8*1), 108(SP)(R5*1), R6, (R0)(R4*1) // 2c00486c45ae6c564460
	CMPC3 R5, (R4), 40(SP)                   // 295564ae28
	CMPC3 R1, 127(R10)(R13*1), 112(SP)       // 29514daa7fae70
	CMPC3 $63, (R2), (SP)(R7*1)              // 293f62476e
	CMPC5 R9, 80(SP)(R8*1), -1(R9), $0, (R3) // 2d5948ae50a9ff0063
	CMPC5 R8, 4(SP), (R8), $1000, -32769(R5)(R12*1) // 2d58ae04688fe8034ce5ff7fffff
	CMPC5 $63, (g), (R13), R0, -100000(R13)  // 2d3f6b6d50ed6079feff
	LOCC R10, $-1000, 32767(R10)             // 3a5a8f18fccaff7f
	LOCC (R2), (R0), (R13)(R5*1)             // 3a6260456d
	LOCC (R13), (g), (R6)(R10*1)             // 3a6d6b4a66
	SKPC -1(R2), (R3), 48(SP)                // 3ba2ff63ae30
	SKPC $-5, R0, 127(R9)(R5*1)              // 3b8ffb5045a97f
	SKPC (R12), (R4), (R0)(g*1)              // 3b6c644b60
	SCANC R8, (SP), (R8)(R0*1), (R13)        // 2a586e40686d
	SCANC (SP), (SP), 100000(R9)(R5*1), R10  // 2a6e6e45e9a08601005a
	SCANC -100000(R3), 1000(R7), (R2), 152(SP) // 2ae36079feffc7e80362ce9800
	SPANC $0, (R2), 127(R8), $-1             // 2b0062a87f8fff
	SPANC R6, (SP), (SP), g                  // 2b566e6e5b
	SPANC (R7)(R1*2), (SP)(R7*1), 136(SP), -129(R6)(R12*1) // 2b4167476ece88004cc67fff
	INDEX (SP)(g*4), -100000(R10), 128(R10)(R6*4), R0, (SP), R3 // 0a4b6eea6079feff46ca8000506e53
	INDEX (R7), R4, R6, $-128, g, R2         // 0a6754568f80ffffff5b52
	INDEX R10, R2, (R2)(R0*4), R4, R8, 124(SP) // 0a5a5240625458ae7c
	INSQUE -129(R4), (g)                     // 0ec47fff6b
	INSQUE 124(SP), 36(SP)                   // 0eae7cae24
	INSQUE (R1), (R5)                        // 0e6165
	REMQUE -129(R1), R3                      // 0fc17fff53
	REMQUE (R5), (SP)                        // 0f656e
	REMQUE -32769(R12), (R1)                 // 0fecff7fffff61
	MOVPSL 136(SP)                           // dcce8800
	MOVPSL R8                                // dc58
	MOVPSL R2                                // dc52
	BISPSW R7                                // b857
	BISPSW g                                 // b85b
	BISPSW R7                                // b857
	BICPSW $0                                // b900
	BICPSW (R3)                              // b963
	BICPSW $127                              // b98f7f00
	CALLG 32767(R9), 12(SP)                  // fac9ff7fae0c
	CALLG 28(SP)(R5*1), -32769(R3)           // fa45ae1ce3ff7fffff
	CALLG (SP)(R9*1), 32768(R6)(R13*1)       // fa496e4de600800000
	CHMK R0                                  // bc50
	CHMK 116(SP)(R3*2)                       // bc43ae74
	CHMK 100000(R9)                          // bce9a0860100
	PROBER R1, R5, (R0)                      // 0c515560
	PROBER $1, R2, (R3)                      // 0c015263
	PROBER (SP), (R8)(R2*2), (R7)            // 0c6e426867
	PROBEW (SP)(R7*1), R7, 32767(R2)(R10*1)  // 0d476e574ac2ff7f
	PROBEW (R0)(R2*1), R1, -32769(R2)        // 0d426051e2ff7fffff
	PROBEW $63, $1000, (R7)                  // 0d3f8fe80367

	// Constants, in the shortest form
	MOVL $0, R1                              // d451
	MOVL $63, R1                             // d03f51
	MOVL $-1, R1                             // d20051
	MOVL $-64, R1                            // d23f51
	MOVL $200, R1                            // 9a8fc851
	MOVL $256, R1                            // 9c032051
	MOVL $-2147483648, R1                    // 9c1a2051
	MOVL $1000, R1                           // 3c8fe80351
	MOVL $100000, R1                         // d08fa086010051
	MOVB $0, (R1)                            // 9461
	MOVW $0, (R1)                            // b461

	// Three operands become two
	ADDL3 R1, R2, R2                         // c05152
	ADDL3 R2, R1, R2                         // c05152
	SUBL3 R1, R2, R2                         // c25152
	SUBL3 R2, R1, R2                         // c3525152

	// Memory
	MOVL *4(R1), R2                          // d0b10452
	MOVL 2147491824, R2                      // d09ff01f008052
	MOVL (R1)(R2*4), R3                      // d0426153
	MOVL sym(SB), R2                         // d0ef0000000052
	MOVL $sym(SB), R2                        // 9eef0000000052
	POPL R1                                  // d08e51
	PUSHQ R1                                 // 7d517e
	POPQ R1                                  // 7d8e51

	// Branches. That to the next instruction has the displacement 0.
	CALL sym(SB)                             // 16ef00000000
	JMP sym(SB)                              // 17ef00000000
	CALL R1                                  // 1661
	JMP R1                                   // 1761
	CALL 4(R1)                               // 16a104
	BNEQ 1(PC)                               // 1200
	BLSSU 1(PC)                              // BCS 1(PC) // 1f00
	BLBS R1, 1(PC)                           // e85100
	SOBGTR R1, 1(PC)                         // f55100
	AOBLSS $10, R1, 1(PC)                    // f20a5100
	BBS $3, R1, 1(PC)                        // e0035100
	ACBL $10, $1, R1, 1(PC)                  // f10a01510000
	NOOP                                     // 01
	JMP 1(PC)                                // 1100
	CALL 1(PC)                               // 300000
	NOOP                                     // 01
	UNDEF                                    // 00
