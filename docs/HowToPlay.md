## Card Fight — How to Play

This is a simple terminal card-battle game for two players played on one machine.

### Objective
- Reduce your opponent’s HP to 0, or win if your opponent must draw a card but cannot (deck-out).

### Key Terms
- Deck: Your draw pile.
- Hand: Cards you hold.
- Field: Up to 3 cards you have in play.
- Stance: Each field card is either Attack or Defense.

### Stats and Limits
- Starting HP: 30.
- First hand size: 3 cards.
- Max hand size: 5 (draw still allowed; use responsibly).
- Max field size: 3.
- Card stats: ATK, DEF (capped by balance constants).

### Game Start
1. Launch the program. Choose “Start game”.
2. Enter Player 1 and Player 2 names.
3. Each player draws their first hand.
4. A coin toss decides who takes the first turn.
5. Turn count starts at 1.

### Turn Structure (for the active player)
1) Upkeep
   - All your per-turn flags reset (summon/battle/stance-change availability).
   - Battle Phase is unlocked.
   - Draw 1 card. If your deck is empty when you must draw, you immediately lose (deck-out).

2) Main Actions (menu options 1–9)
   - Menu items are colored: green = available, red = unavailable.
   - 1. View hand: Show cards in hand.
   - 2. View deck count: Show remaining cards in deck.
   - 3. Inspect hand card: View details for a card in your hand.
   - 4. Inspect field card: View details for a card on your field.
   - 5. Summon from hand: Place 1 card from hand to your field in a chosen stance (Attack or Defense). Rules:
     - Only 1 summon per turn.
     - Field cannot exceed 3 cards.
     - The summoned card is marked “Summoned this turn” and cannot change stance this turn.
   - 6. Change stance: Choose one of your field cards and toggle Attack/Defense.
     - Each card may change stance at most once per turn.
     - A card summoned this turn cannot change stance.
   - 7. Battle Phase: Declare one battle at a time.
     - The very first turn of the duel cannot enter Battle Phase (skip on turn 1).
     - You must select an attacker card that:
       - Is on your field.
       - Is in Attack stance.
       - Has not attacked yet this turn.
     - If the opponent has field cards: choose one target to battle.
       - Damage = ResolveBattle(attacker, defender, defenderStance).
       - If damage > 0: opponent loses that much HP, and the defender is defeated and moved to opponent’s discard.
       - If damage < 0: you lose HP equal to -damage.
       - If damage = 0: no HP change.
     - If the opponent has no field cards: you deal direct damage to opponent equal to attacker ATK.
     - Each card can attack at most once per turn.
   - 8. End Battle Phase: Lock the battle phase so no more battles can occur this turn.
   - 9. Finish turn: End your turn and pass to the opponent. Turn count increases.

3) End of Turn
   - After finishing, it becomes the opponent’s turn.

### Battle Details
- Attacker must be in Attack stance.
- Defender can be in Attack or Defense stance.
- ResolveBattle uses the defender’s DEF when in Defense stance; otherwise defender’s ATK.
- Positive damage means attacker overpowered the defender; negative means attacker is overpowered.

### Win Conditions
- HP reaches 0: that player loses.
- Deck-out: when a player must draw at start of their turn but cannot, they lose immediately.

### Tips
- Summon early to build board presence within the 3-card limit.
- Remember summoned cards cannot change stance that same turn.
- Lock the Battle Phase (option 8) when you want to prevent accidental extra battles.


