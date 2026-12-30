# Modelos saturados

A compacidade garante que qualquer tipo consistente único sobre $A \subseteq M$ pode ser realizado em *alguma* extensão elementar de $\mathcal{M}$, mas modelos comuns como $(\mathbb{Q}, <)$ ainda omitem incontáveis tipos (como os cortes de Dedekind irracionais sobre $\mathbb{Q}$). Um **modelo $\kappa$-saturado** é uma estrutura ricamente povoada que realiza *todo* tipo completo sobre todo subconjunto de parâmetros de tamanho estritamente menor que $\kappa$. Modelos saturados unificam universalidade e homogeneidade, permitindo provas de unicidade por ida e volta e servindo como "modelos monstro" na teoria da estabilidade moderna.

## kappa-saturação e realização de tipos sobre conjuntos pequenos de parâmetros

Uma $\mathcal{L}$-estrutura infinita $\mathcal{M}$ é **$\kappa$-saturada** (para um cardinal infinito $\kappa$) se, para todo subconjunto $A \subseteq M$ com $|A| < \kappa$ e todo 1-tipo completo $p \in S_1^{\mathcal{M}}(A)$, $p$ é realizado em $\mathcal{M}$. Por indução sobre $n$, realizar todos os 1-tipos sobre conjuntos de tamanho $< \kappa$ implica automaticamente realizar todos os $n$-tipos sobre conjuntos de tamanho $< \kappa$. Uma estrutura $\mathcal{M}$ é simplesmente chamada **saturada** se for $|M|$-saturada. Assim, $(\mathbb{Q}, <)$ é $\aleph_0$-saturada (saturada, pois $|\mathbb{Q}| = \aleph_0$ e todo tipo sobre um conjunto finito $A \subset \mathbb{Q}$ é realizado em $\mathbb{Q}$), enquanto $(\mathbb{R}, <)$ *não* é $\aleph_1$-saturada porque o conjunto enumerável $\mathbb{N} \subset \mathbb{R}$ deixa o tipo $\{x > n : n \in \mathbb{N}\}$ não realizado.

## Universalidade, homogeneidade e unicidade dos modelos saturados

A saturação produz duas simetrias estruturais extraordinárias. Primeiro, todo modelo $\kappa$-saturado $\mathcal{M}$ é **$\kappa^+$-universal**: todo modelo $\mathcal{N} \equiv \mathcal{M}$ de tamanho no máximo $\kappa$ se imerge elementarmente em $\mathcal{M}$. Segundo, $\mathcal{M}$ é **$\kappa$-homogêneo**: toda aplicação elementar parcial $f \colon A \to M$ com $|A| < \kappa$ se estende a uma aplicação elementar que cobre qualquer elemento adicional $a \in M$ (e, quando $|M| = \kappa$, a um automorfismo total de $\mathcal{M}$). Combinando esses fatos por ida e volta transfinita, prova-se que quaisquer dois modelos saturados elementarmente equivalentes de *mesma* cardinalidade $\kappa$ são isomorfos.

## Limites de existência, hipóteses do contínuo e saturação enumerável

Construir um modelo $\kappa$-saturado de tamanho $\kappa$ exige realizar todos os tipos em $\bigcup_{|A| < \kappa} S_1(A)$ ao longo de uma cadeia elementar de comprimento $\kappa$. Para uma teoria enumerável $T$, um **modelo enumerável $\aleph_0$-saturado** existe se e somente se $|S_n(T)| \le \aleph_0$ para todo $n \ge 1$ ($T$ é **pequena**). Para $\kappa$ não enumerável, um modelo saturado de tamanho $\kappa$ sempre existe quando $\kappa^{<\kappa} = \kappa$ (por exemplo, $\kappa = \aleph_1$ sob a HC, ou qualquer cardinal inacessível), ou incondicionalmente quando $T$ é $\kappa$-estável ($|S_1(A)| \le \kappa$ sempre que $|A| \le \kappa$).

## Definição

Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura infinita e $\kappa$ um cardinal infinito.
1. $\mathcal{M}$ é **$\kappa$-saturada** se, e somente se, para todo $A \subseteq M$ com $|A| < \kappa$, todo $p \in S_1^{\mathcal{M}}(A)$ é realizado em $\mathcal{M}$.
2. $\mathcal{M}$ é **saturada** se, e somente se, $\mathcal{M}$ é $|M|$-saturada.
3. $\mathcal{M}$ é **$\kappa$-homogênea** se, e somente se, sempre que $A \subseteq M$ tem $|A| < \kappa$, $f \colon A \to M$ é uma aplicação elementar parcial e $a \in M$, existe $b \in M$ tal que $f \cup \{(a, b)\}$ é elementar parcial.

## Teorema

**Unicidade dos Modelos Saturados.** Se $\mathcal{M}$ e $\mathcal{N}$ são $\mathcal{L}$-estruturas saturadas elementarmente equivalentes de mesma cardinalidade infinita $\kappa = |M| = |N|$, então $\mathcal{M} \cong \mathcal{N}$.

## Demonstração

Enumere $M = \{a_\alpha : \alpha < \kappa\}$ e $N = \{b_\alpha : \alpha < \kappa\}$. Construa por recursão transfinita uma cadeia crescente contínua de aplicações elementares parciais $\{f_\alpha : \alpha < \kappa\}$ de $\mathcal{M}$ em $\mathcal{N}$ com $|\mathrm{dom}(f_\alpha)| < \kappa$. Em $\alpha = 0$, defina $f_0 = \emptyset$, que é elementar parcial porque $\mathcal{M} \equiv \mathcal{N}$. Em um limite $\lambda < \kappa$, defina $f_\lambda = \bigcup_{\alpha < \lambda} f_\alpha$; a união de uma cadeia de aplicações elementares parciais é elementar parcial, e seu domínio tem tamanho no máximo $\max(|\lambda|, \aleph_0) < \kappa$ (para $\kappa = \aleph_0$ não há ordinal limite não nulo abaixo de $\kappa$, enquanto para $\kappa$ não enumerável valem tanto $|\lambda| < \kappa$ quanto $\aleph_0 < \kappa$). No passo sucessor $\alpha + 1$, realize primeiro o movimento **Forth** sobre $a_\alpha$: seja $p(x) = \mathrm{tp}^{\mathcal{M}}(a_\alpha / \mathrm{dom}(f_\alpha))$ e empurre seus parâmetros por $f_\alpha$ para obter um tipo completo $f_\alpha(p) \in S_1^{\mathcal{N}}(\mathrm{ran}(f_\alpha))$. Como $|\mathrm{ran}(f_\alpha)| < \kappa$ e $\mathcal{N}$ é $\kappa$-saturada, algum $c \in N$ realiza $f_\alpha(p)$, tornando $g_\alpha = f_\alpha \cup \{(a_\alpha, c)\}$ elementar parcial. Em seguida, realize o movimento **Back** simetricamente sobre $b_\alpha$ usando a $\kappa$-saturação de $\mathcal{M}$ para obter $f_{\alpha+1} \supseteq g_\alpha$ com $b_\alpha \in \mathrm{ran}(f_{\alpha+1})$. Por fim, $f = \bigcup_{\alpha < \kappa} f_\alpha$ é uma imersão elementar total e sobrejetora, logo um isomorfismo $\mathcal{M} \cong \mathcal{N}$.

## Exemplo resolvido

Verifique a $\aleph_0$-saturação de $(\mathbb{Q}, <)$ e examine contagens finitas de subconjuntos de parâmetros que orientam as verificações de saturação. Em $(\mathbb{Q}, <)$, tome qualquer conjunto finito de parâmetros $A = \{a_1 < \dots < a_m\} \subset \mathbb{Q}$. Todo 1-tipo completo sobre $A$ é $x = a_i$ (já realizado por $a_i$), $x < a_1$ (realizado por $a_1 - 1$), $a_i < x < a_{i+1}$ (realizado por $(a_i + a_{i+1})/2$) ou $a_m < x$ (realizado por $a_m + 1$). Assim, todos os $2m + 1$ tipos sobre $A$ são realizados, provando que $(\mathbb{Q}, <)$ é $\aleph_0$-saturada. Dentro de uma amostra finita de $n$ elementos, o número de subconjuntos de parâmetros de tamanho estritamente menor que $k$ é $\sum_{j=0}^{k-1} \binom{n}{j}$ (para $n = 6, k = 3$: $1 + 6 + 15 = 22$).

## Contraexemplo

Completude e não enumerabilidade não tornam um modelo $\aleph_1$-saturado. Tome $\mathcal{M} = (\mathbb{R}, <)$, que tem cardinalidade $2^{\aleph_0} \ge \aleph_1$ e é até Dedekind-completo! Seja $A = \mathbb{N} \subset \mathbb{R}$, de modo que $|A| = \aleph_0 < \aleph_1$. O tipo parcial $p(x) = \{x > n : n \in \mathbb{N}\}$ é finitamente satisfatível em $\mathbb{R}$ (todo subconjunto finito é limitado superiormente por $\max(n_i) + 1$), mas nenhum número real excede todo número natural. Logo, $(\mathbb{R}, <)$ omite $p$ e não é $\aleph_1$-saturada (embora seja $\aleph_0$-saturada).

### Erro comum

Um erro comum é confundir a completude de Dedekind de $(\mathbb{R}, <)$ com a saturação da teoria dos modelos. A completude de Dedekind preenche cortes limitados, mas a $\aleph_1$-saturação exige preencher *todos* os cortes sobre conjuntos enumeráveis—incluindo cortes ilimitados acima de $\mathbb{N}$ e cortes infinitesimais $\{0 < x < 1/n : n \ge 1\}$—que apenas extensões ordenadas não arquimedianas podem realizar.

## Conceitos relacionados

Esta lição se baseia em Tipos e espaços de tipos e no Teorema da compacidade.
