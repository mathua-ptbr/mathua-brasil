# Teorema da compacidade

Coleções infinitas de axiomas aparecem em toda a matemática, desde a definição de grupos sem torção até a construção de números não padrão infinitamente maiores que qualquer inteiro. O Teorema da Compacidade reduz a satisfatibilidade global de um conjunto arbitrário de sentenças de primeira ordem à verificação apenas de seus subconjuntos finitos. Essa ponte entre o finito e o infinito decorre imediatamente da finitude das provas formais juntamente com o Teorema da Completude de Gödel, e impõe limites estritos ao que a lógica de primeira ordem pode expressar.

## Satisfatibilidade finita e o princípio da compacidade

Um conjunto de sentenças de primeira ordem $\Gamma$ é **finitamente satisfatível** se todo subconjunto finito $\Gamma_0 \subseteq \Gamma$ tem um modelo. O Teorema da Compacidade afirma que $\Gamma$ tem um modelo se e somente se $\Gamma$ é finitamente satisfatível. Equivalentemente, na forma de consequência, $\Gamma \models \varphi$ vale se e somente se existe um subconjunto finito $\Gamma_0 \subseteq \Gamma$ tal que $\Gamma_0 \models \varphi$. Sobre um conjunto finito de premissas de tamanho $m$, testar todos os subconjuntos de tamanho no máximo $k$ examina $\sum_{j=0}^k \binom{m}{j}$ subconjuntos.

## Construção de modelos não padrão e modelos infinitos

A compacidade prova imediatamente o **Princípio do Crescimento Infinito**: se uma teoria de primeira ordem $T$ tem modelos finitos arbitrariamente grandes (ou um modelo infinito), então $T$ tem um modelo infinito — e, de fato, modelos contendo elementos que realizam famílias infinitas consistentes arbitrárias de restrições. Por exemplo, acrescentar uma nova constante $c$ e o conjunto infinito de axiomas $\{c > \underline{n} : n \in \mathbb{N}\}$ à teoria de primeira ordem completa $\mathrm{Th}(\mathbb{N}, +, \cdot, <)$ é finitamente satisfatível (interprete $c$ como $N + 1$ para qualquer subconjunto finito com índice máximo $N$), produzindo um **modelo não padrão da aritmética** contendo um elemento infinito $c^{\mathcal{M}}$ acima de todo número natural padrão.

## Limitações expressivas da lógica de primeira ordem

Como a compacidade força modelos finitos arbitrariamente grandes a transbordarem para modelos infinitos, várias propriedades matemáticas naturais não podem ser expressas por nenhuma sentença de primeira ordem isolada nem mesmo por qualquer conjunto de sentenças de primeira ordem. Nem a **finitude** de um domínio, nem a **conexidade de grafos** (existência de um caminho finito entre dois vértices), nem a **ordem arquimediana**, nem a **boa ordenação** são axiomatizáveis em primeira ordem. Toda falha desse tipo segue um modelo uniforme: acrescente constantes e um conjunto infinito de axiomas que afirmam a configuração proibida, verifique que todo subconjunto finito vale em modelos finitos padrão e invoque a compacidade.

## Definição

Seja $\mathcal{L}$ uma linguagem de primeira ordem e $\Gamma$ um conjunto de $\mathcal{L}$-sentenças.
1. $\Gamma$ é **finitamente satisfatível** se, e somente se, para todo subconjunto finito $\Gamma_0 \subseteq \Gamma$, existe uma $\mathcal{L}$-estrutura $\mathcal{M}$ tal que $\mathcal{M} \models \Gamma_0$.
2. Uma classe $\mathcal{K}$ de $\mathcal{L}$-estruturas é **elementar** (axiomatizável) se, e somente se, $\mathcal{K} = \mathrm{Mod}(T) = \{\mathcal{M} : \mathcal{M} \models T\}$ para algum conjunto de $\mathcal{L}$-sentenças $T$; ela é **finitamente axiomatizável** se $T$ puder ser escolhido finito.

## Teorema

**Teorema da Compacidade de Primeira Ordem.** Um conjunto de sentenças de primeira ordem $\Gamma$ tem um modelo se e somente se todo subconjunto finito $\Gamma_0 \subseteq \Gamma$ tem um modelo.

## Demonstração

Se $\mathcal{M} \models \Gamma$, então $\mathcal{M} \models \Gamma_0$ para todo $\Gamma_0 \subseteq \Gamma$ finito. Reciprocamente, suponha que todo subconjunto finito de $\Gamma$ tenha um modelo. Se $\Gamma$ fosse sintaticamente inconsistente, existiria uma derivação formal $\Gamma \vdash \bot$. Como toda prova formal é uma sequência finita de fórmulas, apenas finitas premissas $\gamma_1, \dots, \gamma_k \in \Gamma$ aparecem nessa derivação, logo $\Gamma_0 = \{\gamma_1, \dots, \gamma_k\} \vdash \bot$. Pelo Teorema da Correcção, $\Gamma_0 \models \bot$, contradizendo a hipótese de que o subconjunto finito $\Gamma_0$ tem um modelo. Portanto $\Gamma$ é sintaticamente consistente. Pelo Teorema da Completude de Gödel, $\Gamma$ tem um modelo.

## Exemplo resolvido

Mostre que a classe das estruturas finitas não é axiomatizável em primeira ordem e avalie o limiar testemunha para um subconjunto finito de axiomas de limitação de tamanho. Para cada $n \ge 2$, seja $\sigma_{\ge n}$ a sentença
$$\exists x_1 \dots \exists x_n \bigwedge_{1 \le i < j \le n} (x_i \neq x_j),$$
que tem $\binom{n}{2}$ conjunções de distinção dois a dois (para $n = 6$, $\binom{6}{2} = 15$ desigualdades). Suponha, por contradição, que uma teoria $T$ axiomatizasse todas as estruturas finitas. Forme $\Gamma = T \cup \{\sigma_{\ge n} : n \ge 2\}$. Qualquer subconjunto finito $\Gamma_0 \subseteq \Gamma$ envolve apenas finitos $\sigma_{\ge n}$, com índice máximo $N$; um domínio finito de tamanho $N$ modela tanto $T$ quanto $\Gamma_0$. Pela Compacidade, $\Gamma$ tem um modelo $\mathcal{M}$, que satisfaz todo $\sigma_{\ge n}$ e é, portanto, infinito — contradizendo $\mathcal{M} \models T$.

## Contraexemplo

A compacidade falha na **lógica infinitária** $\mathcal{L}_{\omega_1, \omega}$ (que permite disjunções enumeráveis) e na **lógica de segunda ordem padrão**. Em $\mathcal{L}_{\omega_1, \omega}$, tome o conjunto $\Gamma = \{c \neq \underline{n} : n \in \mathbb{N}\} \cup \{\bigvee_{n \in \mathbb{N}} (c = \underline{n})\}$ sobre a linguagem da aritmética. Todo subconjunto finito $\Gamma_0$ omite infinitas equações $c \neq \underline{n}$, de modo que interpretar $c$ como um inteiro omitido satisfaz $\Gamma_0$; no entanto, nenhuma estrutura pode satisfazer $\Gamma$ como um todo, pois a disjunção enumerável força $c$ a ser igual a algum $\underline{n}$.

### Erro comum

Um erro frequente é concluir, a partir da compacidade, que se uma sentença $\varphi$ vale em *algum* modelo finito de tamanho $n$ para todo $n$, então $\varphi$ vale em *todos* os modelos infinitos. A compacidade garante apenas a existência de *pelo menos um* modelo infinito que satisfaz $\varphi$ (por exemplo, corpos finitos de ordem prima $p$ existem para $p$ arbitrariamente grande, logo os axiomas de corpo têm um modelo infinito; no entanto, $\exists x\,(x^2 = -1)$ falha em $\mathbb{R}$, apesar de valer em infinitos corpos finitos $\mathbb{F}_p$ com $p \equiv 1 \pmod 4$).

## Conceitos relacionados

Esta lição baseia-se no teorema da completude de Gödel e no axioma da completude. Ela fornece a base para os ultraprodutos e o teorema de Łoś e para os modelos saturados.
