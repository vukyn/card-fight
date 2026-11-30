# Phe Tây Du (`CRD-013`)

## Planned cards (fixed, not built yet)

The faction's fixed card list: sections, every card with its type, rarity, stats, cost and effect, what each card still waits on, the counts and the owner's approval. Moved out of `TODO.md` on 2026-11-30 (todo-audit); `TODO.md` keeps only the item's status. Update the "needs" column here when an engine item ships.

**1. Thầy trò thỉnh kinh** (Đường Tăng draws the attacks, the disciples each have a role)
| card | type · rarity · ATK/DEF · cost | effect | needs |
| --- | --- | --- | --- |
| Sun Wukong / Tôn Ngộ Không | monster · legendary · 7/5 · Hiến tế 2 | Bay (Cân Đẩu Vân). Bất tử (2) (72 phép biến hoá). Mỗi lượt: đặt token Khỉ Phân Thân (Monkey Clone, 2/1) vào 1 ô trống. | `CRD-016` |
| Tang Sanzang / Đường Tăng | monster · rare · 0/4 | Khiêu khích. Trên sân: Tôn Ngộ Không, Trư Bát Giới, Sa Tăng của bạn +2 ATK. | `EFX-056` |
| Zhu Bajie / Trư Bát Giới | monster · epic · 5/6 · Hiến tế 1 | Cuối lượt: nếu không tấn công, hồi 2 HP. | `CRD-016` |
| Sha Wujing / Sa Tăng | monster · common · 2/5 | Bị phá: rút 1 lá. | `CRD-016` |
| White Dragon Horse / Bạch Long Mã | monster · rare · 3/2 · Hiện diện ("Tang Sanzang") | Bay. | `CRD-016` |
| Ruyi Jingu Bang / Như Ý Kim Cô Bổng | equip · epic | Chỉ gắn cho quái Phe Tây Du: +2 ATK; gắn cho Tôn Ngộ Không thì +4. | `EFX-056` |
| Golden Headband / Vòng Kim Cô | equip · rare | Gắn lên 1 quái đối thủ: −2 ATK (không dưới 0). Khi bạn có Đường Tăng trên sân, quái đó không tấn công được. | `EFX-068` |
| Eighty-One Tribulations / 81 Kiếp Nạn | continuous spell · epic | Mỗi khi 1 quái Phe Tây Du của bạn bị phá: +1 Nạn. Đủ 9 Nạn: rút 3 lá, rồi phép này vào mộ. | `EFX-062`, `EFX-069` |
| Flowing Sand River / Lưu Sa Hà | trap · common | Khi bị tấn công: chuyển đòn sang Sa Tăng của bạn. | `CRD-016` |

**2. Thiên Đình** (strong monsters, costly, lock the opponent)
| card | type · rarity · ATK/DEF · cost | effect | needs |
| --- | --- | --- | --- |
| Jade Emperor / Ngọc Hoàng | monster · legendary · 4/8 · Hiến tế 2 | Khi được Triệu hồi thường: Triệu hồi ĐB Nhị Lang Thần hoặc Na Tra từ tay hoặc deck. | `CRD-016` |
| Erlang Shen / Nhị Lang Thần | monster · epic · 6/4 · Hiến tế 1 | Khi được Triệu hồi thường: đặt token Hao Thiên Khuyển (Celestial Hound, 2/1). Khi tấn công: quái bị tấn công −3 DEF. | `CRD-016` |
| Nezha / Na Tra | monster · rare · 4/2 | Bay. Mỗi lượt: trả 2 HP, đánh thêm 1 lần. | `CRD-016` |
| Taishang Laojun / Thái Thượng Lão Quân | monster · rare · 1/4 | Khi được Triệu hồi thường: lấy Lò Luyện Đan từ deck lên tay. Mỗi lượt: hiến tế 1 quái khác của bạn, rút 2 lá. | `EFX-058` (the search; the rest `CRD-016`) |
| Guanyin / Quan Âm Bồ Tát | monster · epic · 2/6 · Hiến tế 1 | Mỗi lượt: Triệu hồi ĐB 1 quái Phe Tây Du từ mộ của bạn. | `CRD-016` |
| Heavenly Soldier / Thiên Binh | monster · common · 4/2 · Hiện diện (Phe Tây Du) | — | `CRD-016` |
| Five Elements Mountain / Ngũ Hành Sơn | instant · rare | Trói 1 quái đối thủ: không tấn công được đến hết lượt sau. | `CRD-016` |
| Peach of Immortality / Bàn Đào | instant · rare | Hồi 4 HP; có Tôn Ngộ Không trên sân thì rút thêm 2 lá. | `CRD-016` (`own_field()` in `on_cast` since `CRD-015`) |
| Alchemy Furnace / Lò Luyện Đan | continuous spell · epic · 3 turns | Cuối lượt của bạn: +1 Kim Đan (tối đa 3). Mỗi lượt: dùng 1 Kim Đan, hồi 3 HP hoặc +2 ATK cho 1 quái đến hết lượt. | `EFX-062` (incl. a timed +ATK from an activation) |
| Heavenly Palace / Thiên Đình | environment · epic | +1 ATK cho quái Phe Tây Du. Mỗi lượt: đặt 1 token Thiên Binh Thủ Vệ (Heavenly Guard, 1/2) vào ô trống. | `CRD-016` |
| Heaven's Net / Thiên La Địa Võng | trap · rare | Khi đối thủ đánh thẳng vào bạn: huỷ đòn. Nếu quái tấn công có Bay, phá huỷ nó. | `CRD-016` (the cancel), `EFX-064` + `flying` on `ctx.event.attacker` (the destroy) |
| Fiery Golden Eyes / Hoả Nhãn Kim Tinh | trap · rare | Khi đối thủ Triệu hồi thường: lật ngửa mọi lá úp của đối thủ (nhìn thấu yêu quái). | `EFX-063` |
| 72 Transformations / 72 Phép Thần Thông | trap · rare | Khi quái Phe Tây Du của bạn bị tấn công: huỷ đòn. Nếu là Tôn Ngộ Không: đặt thêm 1 token Khỉ Phân Thân. | `CRD-016` (the cancel), `EFX-070` (the token) |

**3. Yêu quái động** (fast hitters, direct damage, disruption)
| card | type · rarity · ATK/DEF · cost | effect | needs |
| --- | --- | --- | --- |
| Bull Demon King / Ngưu Ma Vương | monster · legendary · 7/6 · Hiến tế 2 | Tiêu diệt: +1 ATK. Trên sân: Thiết Phiến Công Chúa và Hồng Hài Nhi của bạn +2 ATK. | `EFX-056` |
| Princess Iron Fan / Thiết Phiến Công Chúa | monster · rare · 3/3 | Mỗi lượt: đưa 1 quái đối thủ về tay chủ nó (Quạt Ba Tiêu). | `EFX-060` |
| Red Boy / Hồng Hài Nhi | monster · rare · 4/1 | Tiêu diệt: gây 2 sát thương cho đối thủ. | `CRD-016` |
| Golden & Silver Horn Kings / Kim Giác Ngân Giác | monster · epic · 4/4 · Hiến tế 1 | Khi được Triệu hồi thường: lấy Bình Hồ Lô từ deck lên tay. | `EFX-058` |
| White Bone Demon / Bạch Cốt Tinh | monster · common · 2/2 | Bị phá: có thể Triệu hồi ĐB 1 Bạch Cốt Tinh từ deck. | `CRD-016` |
| Minor Demon / Tiểu Yêu | monster · common · 2/1 | Xuống mộ: rút 1 lá. | `CRD-016` |
| Purple-Gold Gourd / Bình Hồ Lô | trap · epic | Khi bị tấn công: Thu hồi quái tấn công về deck của chủ nó. Có Kim Giác Ngân Giác trên sân: rút 1 lá. | `EFX-073` |
| Spider Web / Tơ Nhện | trap · common | Khi bị tấn công: huỷ đòn, và quái tấn công bị trói đến hết lượt sau. | `EFX-070` |
| Flower-Fruit Mountain / Hoa Quả Sơn | environment · rare | +1 ATK cho quái Phe Tây Du. Mỗi lượt: hồi 2 HP. | `CRD-016` |
| Flaming Mountains / Hoả Diệm Sơn | environment · epic | +1 ATK cho quái Phe Tây Du. Đầu lượt của đối thủ: đối thủ mất 1 HP. | `EFX-071` |

Counts: 32 collectable cards (3 tokens not counted: Khỉ Phân Thân, Hao Thiên Khuyển, Thiên Binh Thủ Vệ): 6 common, 13 rare, 10 epic, 3 legendary; 16 monsters, 16 spells and traps (7 traps, 3 environments).
**Approved by the owner 2026-11-30**, including these rulings: Kim Đan caps at 3; the three environments share one shape, +1 ATK for Phe Tây Du plus one perk, and none costs its owner (Hoả Diệm Sơn burns only the opponent); Sa Tăng has no Khiêu khích, so Lưu Sa Hà is not dead (Đường Tăng's Khiêu khích pulls an attack, the trap moves it onto Sa Tăng); every ATK/DEF reduction floors at 0, never negative (`EFX-068` pins it for its negative equip); Heaven's Net and Hoả Nhãn Kim Tinh say "về tay chủ nó" until `EFX-060` makes Thu hồi an in-text term, then read "Thu hồi quái đó" (superseded the same day by the trap rework below).
**Trap rework, owner-approved 2026-11-30** ("đảm bảo các bẫy mới đừng bị trùng lập tính năng"): every trap in the game now has its own mechanic. Heaven's Net was a summon trap that returned the monster (Goblin Trap's shape); it is now the only trap on a direct attack, with a Bay bonus (owner: a trap only against Bay would be dead against a deck without Bay; the cancel works against every deck). Hoả Nhãn Kim Tinh was Goblin Trap's destroy-or-return; it now reveals the opponent's face-down cards. Bình Hồ Lô destroyed the attacker like Cổ Tích's Táo Độc; it now Thu hồi the attacker to its owner's deck (owner: the text says "Thu hồi về deck", never "hút"). Tơ Nhện lost its −3 ATK (Ancient Oath's) and cancels the attack, then locks the attacker.
