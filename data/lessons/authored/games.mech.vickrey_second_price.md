# Second-price Vickrey and ascending English auctions

In a second-price sealed-bid auction the highest bidder wins but pays the second-highest bid. Bidding one's true value is a weakly dominant strategy, making the mechanism simple and efficient under private values. The English ascending auction is strategically equivalent to the second-price auction because the price rises until only the highest-value bidder remains.

## Winner determination and second-price payment

In a second-price auction the winner is the bidder with the highest bid, but the price paid equals the second-highest bid. If the highest bid is $h$ and the second-highest is $s$, the winner pays
$$p=s.$$
For example with bids 140, 110 and 75, the highest bidder wins and pays 110, not 140. The winner's surplus is $h-s$ when the winner's value equals its bid, and the seller's revenue is $s$. The highest bid influences who wins but not how much is paid.

## Truthful bidding and bidder surplus

If a bidder values the item at $v$ and the highest competing bid from rivals is $r$, bidding truthfully wins exactly when $v>r$ and then pays $r$, yielding surplus
$$\max(0,v-r).$$
For example with value 90 and rival bid 65, the bidder wins and earns $90-65=25$; with value 50 and rival bid 65, the bidder loses and earns 0. Truthful bidding is weakly dominant because overbidding cannot improve the price when winning and can cause a loss when overpaying, while underbidding can only lose profitable wins.

## Ascending English auction mechanics

In an ascending English auction the auctioneer raises the standing bid by an increment until no bidder is willing to continue. If the standing bid is $r$ and the required increment is $d$, the next allowable bid is
$$r+d.$$
For example with standing bid 200 and increment 10, the next bid is 210. A bidder with value $v$ is willing to place this bid only if $r+d\le v$, otherwise the bidder drops out. The auction ends when only one bidder remains, and the final price approximates the second-highest value, just as in a sealed-bid Vickrey auction.

## Definition

A second-price sealed-bid auction has $n\ge2$ bidders who simultaneously submit nonnegative bids $b_i$. The bidder with the highest bid wins the object and pays the second-highest bid; all others pay nothing. In an English ascending auction the price rises through announced bids until only one bidder remains. In the independent private values model each bidder knows its own value $v_i$ and values are drawn independently from a common distribution. A strategy is weakly dominant if truthful bidding maximizes expected payoff against every profile of rivals' bids.

## Derivation

Fix the other bidders' bids and let $r$ be their maximum. If a bidder bids $b$, it wins when $b>r$ and pays $r$, yielding utility $v-r$ if $b>r$ and 0 otherwise. If $v>r$, any bid above $r$ yields $v-r>0$ while bidding below $r$ yields 0, so truthful bidding $b=v$ is optimal. If $v<r$, any bid above $r$ would win and yield $v-r<0$ while bidding below $r$ yields 0, so bidding below $r$ is optimal and $b=v$ achieves zero. Thus bidding $v$ is weakly dominant regardless of the distribution of rivals' bids, and the expected surplus conditional on $r$ is $\max(0,v-r)$.

## Worked example

Three bidders have values 120, 95 and 60 and bid truthfully. The highest bid is 120 and the second-highest is 95. The first bidder wins and pays 95, earning surplus $120-95=25$. The seller collects 95. Suppose instead a bidder has value 80 and faces a rival's highest bid of 80. Bidding truthfully yields a tie with zero surplus under any tie-breaking rule and no positive gain; bidding more risks negative surplus and bidding less forgoes no profitable trade. In the English version with standing bid 90 and increment 5, a bidder with value 100 raises to 95 while a bidder with value 90 drops out.

## Counterexample

Truthful bidding is not a strictly dominant strategy because ties can occur. If a bidder faces a rival bid equal to its value, bidding exactly the value and bidding lower both yield zero surplus, so there is no strict advantage. Also the auction is efficient only under private values and no bidder synergies; with common values or budget constraints the simple dominant-strategy argument can fail.

### Common mistake

Students sometimes say the winner pays its own bid or compute surplus as value minus the winning bid rather than value minus the second-highest bid. In a second-price auction the winner pays the highest competing bid, and the bidder's own bid only determines whether it wins.

## Related concepts

This lesson builds on Direct mechanisms and the revelation principle. It provides the foundation for First-price sealed-bid and Dutch auctions and Vickrey-Clarke-Groves mechanisms.
