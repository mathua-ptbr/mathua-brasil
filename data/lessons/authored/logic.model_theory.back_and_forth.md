# Método de ida e volta

Como se pode provar que duas estruturas infinitas enumeráveis — como $(\mathbb{Q}, <)$ e $(\mathbb{Q} \cap (0, 1), <)$ — são isomorfas quando nenhuma fórmula simples de forma fechada funciona em geral? Georg Cantor introduziu o **método de ida e volta**: construir um isomorfismo incrementalmente, estendendo isomorfismos parciais finitos um elemento de cada vez, alternando entre escolher o próximo elemento não coberto do domínio ("ida") e o próximo elemento não coberto do contradomínio ("volta"). Roland Fraisse generalizou posteriormente essa ideia em jogos de rodadas finitas que caracterizam a equivalência elementar para quaisquer duas estruturas, enumeráveis ou não enumeráveis.

## Isomorfismos parciais e as propriedades de extensão de ida e volta

Um **isomorfismo parcial** $p \colon \mathcal{M} \rightharpoonup \mathcal{N}$ é um isomorfismo de uma subestrutura finitamente gerada de $\mathcal{M}$ sobre uma subestrutura de $\mathcal{N}$; em uma assinatura puramente relacional, é simplesmente uma aplicação injetora finita $p \colon \mathrm{dom}(p) \to \mathrm{ran}(p)$ que preserva e reflete toda relação. Uma família não vazia $\mathcal{I}$ de isomorfismos parciais de $\mathcal{M}$ para $\mathcal{N}$ é um **sistema de ida e volta** se, para todo $p \in \mathcal{I}$:
- *(Ida)* para todo $a \in M$, existe $q \in \mathcal{I}$ estendendo $p$ com $a \in \mathrm{dom}(q)$;
- *(Volta)* para todo $b \in N$, existe $q \in \mathcal{I}$ estendendo $p$ com $b \in \mathrm{ran}(q)$.

## Teorema do isomorfismo de Cantor para estruturas enumeráveis

Se $\mathcal{M}$ e $\mathcal{N}$ são $\mathcal{L}$-estruturas **enumeráveis** que admitem um sistema de ida e volta $\mathcal{I}$, então $\mathcal{M} \cong \mathcal{N}$. Enumere $M = \{a_0, a_1, \dots\}$ e $N = \{b_0, b_1, \dots\}$, comece de qualquer $p_0 \in \mathcal{I}$ e alterne: no passo par $2n$, use a Ida para estender $p_{2n}$ de modo que $a_n \in \mathrm{dom}(p_{2n+1})$; no passo ímpar $2n+1$, use a Volta para estender $p_{2n+1}$ de modo que $b_n \in \mathrm{ran}(p_{2n+2})$. A união $h = \bigcup_{k=0}^\infty p_k$ é um isomorfismo bijetor total $\mathcal{M} \cong \mathcal{N}$. Sem o passo de Volta, $h$ seria apenas um mergulho injetor, não necessariamente sobrejetor.

## Jogos de Ehrenfeucht-Fraisse e equivalência elementar

Mesmo quando $\mathcal{M}$ e $\mathcal{N}$ não são enumeráveis, um sistema de ida e volta $\mathcal{I}$ prova que $\mathcal{M} \equiv \mathcal{N}$ (e de fato preserva a verdade de todas as fórmulas de $\mathcal{L}_{\infty, \omega}$). Truncando para $k$ rodadas, obtém-se o **jogo de Ehrenfeucht-Fraisse** $\mathrm{EF}_k(\mathcal{M}, \mathcal{N})$: em cada rodada $r = 1, \dots, k$, o Desafiante escolhe um elemento em $M$ ou em $N$, e o Duplicador responde com um elemento na outra estrutura. O Duplicador vence se, e somente se, a correspondência resultante de $k$ elementos $(a_1, \dots, a_k) \mapsto (b_1, \dots, b_k)$ for um isomorfismo parcial.

## Definição

Sejam $\mathcal{M}$ e $\mathcal{N}$ $\mathcal{L}$-estruturas. Um conjunto não vazio $\mathcal{I}$ de isomorfismos parciais de $\mathcal{M}$ para $\mathcal{N}$ é um **sistema de ida e volta** se, e somente se:
1. *(Ida)* $\forall p \in \mathcal{I}\ \forall a \in M\ \exists q \in \mathcal{I}\ (p \subseteq q \land a \in \mathrm{dom}(q))$;
2. *(Volta)* $\forall p \in \mathcal{I}\ \forall b \in N\ \exists q \in \mathcal{I}\ (p \subseteq q \land b \in \mathrm{ran}(q))$.
Para $k \in \mathbb{N}$, um **sistema de ida e volta de $k$ passos** é uma sequência $\mathcal{I}_0 \supseteq \mathcal{I}_1 \supseteq \dots \supseteq \mathcal{I}_k$ com $\mathcal{I}_k \neq \emptyset$ em que todo $p \in \mathcal{I}_{r+1}$ se estende por ida e volta em $\mathcal{I}_r$.

## Teorema

**Teorema de Cantor-Fraisse.**
1. Se $\mathcal{M}$ e $\mathcal{N}$ são enumeráveis e admitem um sistema de ida e volta $\mathcal{I}$, então $\mathcal{M} \cong \mathcal{N}$ (e todo $p \in \mathcal{I}$ se estende a um isomorfismo total).
2. Para $\mathcal{M}, \mathcal{N}$ arbitrários (de qualquer cardinalidade) em uma assinatura relacional finita, o Duplicador tem uma estratégia vencedora em $\mathrm{EF}_k(\mathcal{M}, \mathcal{N})$ se, e somente se, $\mathcal{M} \equiv_k \mathcal{N}$.

## Demonstração

Para (1), fixe enumerações $M = \{a_n : n < \omega\}$ e $N = \{b_n : n < \omega\}$, e escolha qualquer $p_0 \in \mathcal{I}$. Construa uma cadeia $p_0 \subseteq p_1 \subseteq p_2 \subseteq \dots$ em $\mathcal{I}$ indutivamente: dado $p_{2n} \in \mathcal{I}$, aplique a condição de Ida a $a_n \in M$ para escolher $p_{2n+1} \in \mathcal{I}$ estendendo $p_{2n}$ com $a_n \in \mathrm{dom}(p_{2n+1})$; dado $p_{2n+1} \in \mathcal{I}$, aplique a condição de Volta a $b_n \in N$ para escolher $p_{2n+2} \in \mathcal{I}$ estendendo $p_{2n+1}$ com $b_n \in \mathrm{ran}(p_{2n+2})$. Defina $h = \bigcup_{m=0}^\infty p_m$. Como os $p_m$ formam uma cadeia de funções, $h$ é uma função bem definida; por construção, $\mathrm{dom}(h) = M$ e $\mathrm{ran}(h) = N$. Qualquer tupla finita $\bar{x} \in M^r$ está em $\mathrm{dom}(p_m)$ para $m$ suficientemente grande, onde $p_m$ é um isomorfismo parcial; logo $h$ é injetora e preserva e reflete todas as constantes, funções e relações, provando $h \colon \mathcal{M} \cong \mathcal{N}$. Para a direção direta de (2), prove por indução sobre $r \le k$ que, se o Duplicador tem uma estratégia vencedora a partir da posição $(\bar{a}, \bar{b})$ em $\mathrm{EF}_r$, então $\bar{a}$ e $\bar{b}$ satisfazem as mesmas fórmulas de posto de quantificador $\le r$.

## Exemplo resolvido

Verifique o sistema de ida e volta entre duas ordens lineares densas enumeráveis sem extremos, $\mathcal{M} = (\mathbb{Q}, <)$ e $\mathcal{N} = (\mathbb{Q}, <)$, e conte os isomorfismos parciais finitos em subordens finitas. Seja $\mathcal{I}$ o conjunto de todas as aplicações finitas que preservam a ordem $p \colon \{u_1 < \dots < u_m\} \to \{v_1 < \dots < v_m\}$. Dado qualquer $a \in \mathbb{Q} \setminus \mathrm{dom}(p)$, ou $a < u_1$ (escolha $b < v_1$, sem extremo esquerdo), ou $u_i < a < u_{i+1}$ (escolha $b$ entre $v_i$ e $v_{i+1}$, densidade), ou $u_m < a$ (escolha $b > v_m$, sem extremo direito), de modo que a Ida vale; por simetria, vale a Volta. Observe que um isomorfismo parcial finito em $m$ elementos divide a ordem em $m + 1$ intervalos abertos (lacunas). Entre duas ordens lineares finitas de tamanhos $m = 4$ e $n = 7$, o número de isomorfismos parciais que preservam a ordem com domínio de tamanho $k = 3$ é $\binom{4}{3}\binom{7}{3} = 4 \cdot 35 = 140$, pois escolher quaisquer 3 elementos em $M$ e quaisquer 3 elementos em $N$ determina uma única bijeção crescente entre eles.

## Contraexemplo

A hipótese de **enumerabilidade** no teorema de Cantor não pode ser omitida. Seja $\mathcal{I}$ o conjunto de todas as aplicações finitas que preservam a ordem entre $(\mathbb{Q}, <)$ e $(\mathbb{R}, <)$. Exatamente o mesmo argumento de densidade e ausência de extremos verifica que $\mathcal{I}$ satisfaz tanto a Ida quanto a Volta! Assim, $(\mathbb{Q}, <) \equiv (\mathbb{R}, <)$, mas nenhum isomorfismo pode existir porque $|\mathbb{Q}| = \aleph_0 \neq 2^{\aleph_0} = |\mathbb{R}|$ — a alternância em $\omega$ etapas esgota $\mathbb{Q}$, mas nunca pode esgotar $\mathbb{R}$ não enumerável.

### Erro comum

Os estudantes às vezes verificam apenas a propriedade de Ida e declaram $\mathcal{M} \cong \mathcal{N}$. Toda aplicação finita que preserva a ordem de $(\mathbb{Q}, <)$ para $(\mathbb{Q} \cap [0, \infty), <)$ satisfaz a propriedade de Ida (sempre se pode mergulhar qualquer novo racional acima de 0), mas as duas ordens não são isomorfas porque a segunda tem um menor elemento 0 — o que quebra imediatamente a propriedade de Volta quando $b = 0$ é desafiado após mapear algum $a$ em 1.

## Conceitos relacionados

Esta aula baseia-se em Mergulhos elementares e subestruturas e em Relações, funções e partições.
