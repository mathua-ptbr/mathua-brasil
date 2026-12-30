# Grupo de renormalização no espaço real e coarse graining

Próximo de uma transição de fase contínua, o comprimento de correlação $\xi$ diverge para o infinito, o que significa que as flutuações parecem estatisticamente autossemelhantes em todas as escalas de comprimento entre o espaçamento da rede $a$ e $\xi$. A ideia de bloco de spins de Kadanoff e o grupo de renormalização (GR) de Wilson exploram essa autossemelhança integrando sistematicamente os spins de comprimento de onda curto dentro de blocos de tamanho linear $b > 1$ para produzir um hamiltoniano efetivo em uma rede mais grossa de espaçamento $ba$ com acoplamentos renormalizados $K' = \mathcal{R}_b(K)$. Acompanhar o fluxo dos acoplamentos sob coarse graining iterado explica como a física macroscópica esquece os detalhes microscópicos da rede e flui em direção a pontos fixos universais.

## Decimação e coarse graining por bloco de spins

Seja $K = \beta J$ o acoplamento adimensional de um modelo de Ising em uma rede $\Lambda$. Uma **transformação de GR no espaço real** $\mathcal{R}_b$ particiona $\Lambda$ em blocos disjuntos $B_I$ de escala linear $b > 1$ (cada um contendo $b^d$ spins) e atribui um único spin de bloco $\sigma'_I \in \{-1, +1\}$ por meio de uma regra como a **decimação** (somando os spins intermediários enquanto se mantém cada $b$-ésimo spin) ou a **regra da maioria** (definindo $\sigma'_I = \operatorname{sgn}(\sum_{x \in B_I} \sigma_x)$ para tamanho de bloco ímpar). Somar os pesos de Boltzmann sobre todos os graus de liberdade de spin internos sujeitos a spins de bloco fixos produz o hamiltoniano renormalizado efetivo $H'(\sigma')$ e uma constante aditiva de volume não singular $g(K)$:
$$e^{-H'(\sigma') + N' g(K)} = \sum_{\sigma} P(\sigma' \mid \sigma)\,e^{-H(\sigma)}, \qquad N' = N / b^d.$$
Como $\sum_{\sigma'} P(\sigma' \mid \sigma) = 1$, a função de partição exata é estritamente preservada: $Z_{N}(K) = e^{N' g(K)} Z_{N/b^d}(K')$!

## Recursão exata de decimação em 1D e escalonamento da energia livre

Na cadeia de Ising 1D com campo nulo, a **decimação** com fator de escala $b = 2$ (somando todos os spins de índice par $\sigma_{2k}$) é completamente exata! Para cada par consecutivo $(\sigma_{2k-1}, \sigma_{2k+1})$, somar sobre $\sigma_{2k} = \pm 1$ dá
$$\sum_{\sigma_{2k} = \pm 1} e^{K\sigma_{2k}(\sigma_{2k-1} + \sigma_{2k+1})} = 2\cosh\!\bigl(K(\sigma_{2k-1} + \sigma_{2k+1})\bigr) = e^{g(K) + K'\sigma_{2k-1}\sigma_{2k+1}}.$$
Igualando os dois casos $\sigma_{2k-1}\sigma_{2k+1} = \pm 1$ obtém-se a recursão exata em forma fechada
$$\tanh(K') = \tanh^2(K), \qquad \text{ou para escala geral }b:\;\; \tanh(K') = \bigl(\tanh K\bigr)^b,$$
com $e^{2g(K)} = 4\cosh(2K)$. Dividindo $\ln Z_N(K) = \frac{N}{b}\ln e^{g(K)} + \ln Z_{N/b}(K')$ por $N$ obtém-se a **equação fundamental de escalonamento da energia livre do GR** $\psi(K) = b^{-d} g(K) + b^{-d} \psi(\mathcal{R}_b(K))$!

## Escalonamento do comprimento de correlação e proliferação de acoplamentos

Como o coarse graining encolhe toda distância física pelo fator de escala $b$, o comprimento de correlação adimensional se transforma estritamente como $\xi(\mathcal{R}_b(K)) = \xi(K) / b$. Consequentemente, qualquer ponto fixo $K^* = \mathcal{R}_b(K^*)$ deve ter ou $\xi(K^*) = 0$ (pontos fixos triviais de alta temperatura $K^* = 0$ ou de temperatura zero $K^* = \infty$) ou $\xi(K^*) = \infty$ (um ponto fixo **crítico** não trivial!). Em dimensões $d \ge 2$, a decimação exata gera acoplamentos de vizinhos seguintes e de quatro spins, transformando $\mathcal{R}_b$ em uma aplicação sobre um espaço de dimensão infinita de hamiltonianos.

## Definição

Uma **transformação de grupo de renormalização (GR) no espaço real** de fator de escala linear $b > 1$ em $\mathbb{Z}^d$ é um núcleo de probabilidade de Markov $P(\sigma' \mid \sigma) \ge 0$ ($\sum_{\sigma'} P(\sigma' \mid \sigma) = 1$) que mapeia spins em $\Lambda$ para spins de bloco em $\Lambda'$ ($|\Lambda'| = |\Lambda|/b^d$), induzindo uma aplicação $K' = \mathcal{R}_b(K)$ sobre vetores de acoplamento $K$ e uma constante de volume regular $g(K)$ por meio de
$$e^{|\Lambda'|g(K) - H_{K'}(\sigma')} = \sum_{\sigma} P(\sigma' \mid \sigma)\,e^{-H_K(\sigma)}.$$

## Teorema

**Decimação exata em 1D e escalonamento do comprimento de correlação.** Para a cadeia de Ising 1D de vizinhos mais próximos com campo nulo e acoplamento $K = \beta J \ge 0$ sob decimação exata de $b$ sítios ($b \ge 2$):
1. O acoplamento renormalizado satisfaz $\tanh(K') = (\tanh K)^b$, com pontos fixos exatos APENAS em $K^* = 0$ (estável) e $K^* = \infty$ (instável).
2. O comprimento de correlação adimensional obedece $\xi(K') = \xi(K) / b$ identicamente.
3. A pressão limite satisfaz $\psi(K) = \frac{1}{b}g_b(K) + \frac{1}{b}\psi(K')$ onde, para $b = 2$, $g_2(K) = \frac{1}{2}\ln(4\cosh 2K)$.

## Demonstração

Considere a decimação com $b = 2$ (o caso geral $b$ segue imediatamente de $T^b$). Usando a matriz de transferência $2 \times 2$ de campo nulo $T(K) = \begin{pmatrix} e^K & e^{-K} \\ e^{-K} & e^K \end{pmatrix}$, somar sobre todos os spins pares substitui $T(K)$ por $T(K)^2$:
$$T(K)^2 = \begin{pmatrix} e^{2K} + e^{-2K} & 2 \\ 2 & e^{2K} + e^{-2K} \end{pmatrix} = \begin{pmatrix} 2\cosh(2K) & 2 \\ 2 & 2\cosh(2K) \end{pmatrix}.$$
Iguale $T(K)^2 = e^{g_2(K)} T(K') = e^{g_2(K)}\begin{pmatrix} e^{K'} & e^{-K'} \\ e^{-K'} & e^{K'} \end{pmatrix}$. Multiplicando as entradas diagonais e fora da diagonal obtém-se $e^{2g_2(K)} = 4\cosh(2K)$, logo $g_2(K) = \frac{1}{2}\ln(4\cosh 2K)$. Dividindo a entrada fora da diagonal pela entrada diagonal obtém-se
$$e^{-2K'} = \frac{1}{\cosh(2K)} \implies \tanh(K') = \frac{1 - e^{-2K'}}{1 + e^{-2K'}} = \frac{\cosh(2K) - 1}{\cosh(2K) + 1} = \tanh^2(K).$$
De modo análogo, para $b \ge 2$ inteiro geral, os autovalores de $T(K)^b$ são $(2\cosh K)^b$ e $(2\sinh K)^b$, cuja razão é igual a $(\tanh K)^b = \tanh(K')$.

Para os pontos fixos, $\tanh(K^*) = (\tanh K^*)^b$ em $[0, 1]$ tem APENAS as soluções $\tanh K^* = 0$ ($K^* = 0$) e $\tanh K^* = 1$ ($K^* = \infty$); para todo $0 < K < \infty$, $0 < \tanh K < 1$, então a decimação iterada leva $\tanh(K^{(n)}) = (\tanh K)^{b^n} \to 0$, provando que $K^* = 0$ é globalmente atrator em $[0, \infty)$ (confirmando que não há transição de fase para $T > 0$ em 1D!). Por fim, de $\xi(K) = -1/\ln\tanh(K)$, verificamos diretamente:
$$\xi(K') = -\frac{1}{\ln(\tanh K)^b} = -\frac{1}{b\ln\tanh(K)} = \frac{\xi(K)}{b},$$
e tomando $\frac{1}{N}\ln\operatorname{Tr}(T(K)^N) = \frac{1}{N}\ln\bigl(e^{(N/b)g_b(K)}\operatorname{Tr}(T(K')^{N/b})\bigr)$ obtém-se $\psi(K) = b^{-1}g_b(K) + b^{-1}\psi(K')$.

## Exemplo resolvido

Aplique a decimação com $b = 2$ na cadeia de Ising 1D partindo de $t_0 = \tanh(K_0) = 0,8$ (logo $K_0 = \operatorname{artanh}(0,8) = \frac{1}{2}\ln 9 = \ln 3 \approx 1,0986$).
- Após 1 passo de GR: $t_1 = t_0^2 = (0,8)^2 = 0,64$.
- Após 2 passos de GR: $t_2 = t_1^2 = (0,64)^2 = 0,4096$.
- Verifique os comprimentos de correlação: $\xi_0 = -1/\ln(0,8) \approx 4,4814$, $\xi_1 = -1/\ln(0,64) = \xi_0/2 \approx 2,2407$ e $\xi_2 = \xi_0/4 \approx 1,1204$.
Para um bloco de regra da maioria na rede triangular 2D ($b = \sqrt{3}$, 3 spins por bloco) na aproximação de alta temperatura $K' \approx 2K^2$, o ponto fixo não trivial ocorre em $K^* = 1/2$, ilustrando como $d \ge 2$ desenvolve um ponto fixo crítico instável $0 < K^* < \infty$!

## Contraexemplo

O GR de regra da maioria no espaço real NÃO mapeia sempre um estado de Gibbs em um estado de **Gibbs** (a **patologia do GR** de Griffiths-Pearce / van Enter-Fernandez-Sokal, 1993)! Em $\mathbb{Z}^2$ a temperatura muito baixa ($\beta \gg \beta_c$) com blocos de regra da maioria $2 \times 2$ ou $3 \times 3$, condicionar todos os spins de bloco exteriores a formar um padrão alternado de tabuleiro de xadrez pode induzir uma transição de fase dentro dos micro-spins internos restritos, quebrando a quasilocalidade da medida renormalizada $\mu'$. Assim, a medida renormalizada de spins de bloco pode não admitir NENHUM hamiltoniano efetivo $H'$ absolutamente somável a baixa temperatura, mostrando que o GR rigoroso exige uma restrição cuidadosa a vizinhanças de alta temperatura ou de pequena perturbação.

### Erro comum

Os estudantes frequentemente supõem que a própria aplicação de GR $\mathcal{R}_b(K)$ se torna singular ou não analítica no ponto crítico $K_c$. Ao contrário, $\mathcal{R}_b$ integra apenas um número **finito** de spins por bloco, então $\mathcal{R}_b(K)$ e $g(K)$ são completamente suaves e analíticos mesmo exatamente em $K = K_c$! A não analiticidade da energia livre $\psi(K)$ surge exclusivamente de iterar $\mathcal{R}_b$ infinitas vezes próximo a um ponto fixo instável $K^*$.

## Conceitos relacionados

Esta aula se baseia na Solução por matriz de transferência do modelo de Ising unidimensional. Ela fornece a base para pontos fixos de GR, dimensões de escalonamento e universalidade.
