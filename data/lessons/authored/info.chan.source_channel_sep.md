# Source-channel separation theorem

The source-channel separation theorem states that reliable transmission over a noisy channel without distortion can be accomplished by separately compressing the source and coding the channel, and that joint processing cannot improve the asymptotic rate for a single source and channel.

## Separate source and channel coding

Let a discrete memoryless source have entropy rate $H_s$ bits per source symbol and let a discrete memoryless channel have capacity $C$ bits per channel use. Separate source coding first produces a bitstream at rate slightly above $H_s$ bits per symbol, and a channel code then sends those bits at a rate below $C$ bits per use. The separation strategy succeeds whenever $H_s<C$, with block error probability tending to zero as block lengths grow. The source code removes redundancy and the channel code adds controlled redundancy for protection.

## Rate matching and the separation theorem

Matching rates requires the number of channel uses per source symbol to satisfy $n_c/n_s\ge H_s/C$. Conversely, any reliable end-to-end system transmitting a source of rate $H_s$ over a channel of capacity $C$ must satisfy $H_s\le C$ in the large-block limit, because Fano's inequality and the data-processing chain bound the message information by $n_c C$ while the source block contains about $n_s H_s$ bits of entropy. When the inequality holds strictly, a source code of rate $R_s\in(H_s,C)$ and a channel code of rate $R_c\in(R_s,C)$ can be concatenated with vanishing distortion and error.

## Blocklength accounting and practical caveats

For source block length $n_s$ and entropy $H_s$ bits per symbol the block carries $n_s H_s$ bits. At channel capacity $C$ bits per channel use the minimum number of uses is $\lceil n_s H_s/C\rceil$. A source producing $S$ symbols per second requires channel bit rate at least $S H_s$ bits per second. The theorem is asymptotic and assumes unrestricted delay and code complexity. At finite blocklength joint source-channel coding can exploit residual source redundancy to improve error or distortion performance, and under delay or complexity constraints separation need not be optimal.

## Worked example

Take a source with entropy $H_s=1.5$ bits per symbol and a channel with capacity $C=0.75$ bits per use. The minimum channel uses per source symbol is
$$\frac{H_s}{C}=\frac{1.5}{0.75}=2.$$
A block of 100 source symbols carries $100\cdot 1.5=150$ bits and needs at least $\lceil 150/0.75\rceil=200$ channel uses. If the source produces 1000 symbols per second, the required channel bit rate is $1000\cdot 1.5=1500$ bits per second. These numbers match the rate matching inequality and show how source entropy rather than raw alphabet size sets the channel demand.

## Counterexample

Separation is an asymptotic statement about a single source and a single memoryless channel. For a finite block with delay constraint it is not always optimal: sending an uncompressed correlated source directly through a channel with dense constellation can outperform separate quantization and channel coding at short block lengths. Also for multiple users or channels with side information the simple scalar separation inequality must be replaced by a region or conditional capacity statement. These facts refute the overbroad claim that separate design is optimal in every finite-length setting.

### Common mistake

A common mistake is to use $\log_2|\mathcal X|$ instead of the source entropy rate $H_s$ when computing required channel rate, which overstates the requirement for nonuniform sources. Another error is to multiply source entropy by channel capacity instead of dividing to obtain channel uses per source symbol. Units must be tracked: entropy is bits per symbol, capacity is bits per use and their ratio is uses per symbol.

## Related concepts

This lesson builds on Shannon source coding and channel coding converse and connects to the Shannon-Hartley theorem and AWGN capacity.
