# Automorfismos de Grupos

**Automorfismo:** Um automorfismo de um grupo $G$ é um isomorfismo de $G$ nele mesmo. Os automorfismos formam um grupo $\operatorname{Aut}(G)$ sob composição, com a aplicação identidade como elemento neutro.

## Bijções que preservam a estrutura

Um automorfismo deve ser uma bijção e satisfazer $\varphi(xy) = \varphi(x)\varphi(y)$. Ele leva o elemento neutro no elemento neutro e preserva a ordem de cada elemento, de modo que permuta entre si os elementos de cada ordem. Essa restrição é o que impede que $\operatorname{Aut}(G)$ seja todo o grupo simétrico sobre os elementos.

## Resolvido: Aut(Z_5) tem quatro elementos

Um homomorfismo a partir de $Z_5$ fica determinado pela imagem do gerador 1.

1. Se $\varphi(1) = k$, então $\varphi(n) = nk \bmod 5$.
2. Para que $\varphi$ seja bijetora, $k$ deve gerar $Z_5$, logo $k \in \{1, 2, 3, 4\}$.
3. A multiplicação por cada um desses quatro valores é bijetora.

Assim, $\operatorname{Aut}(Z_5)$ tem $4 = \varphi(5)$ elementos. De modo mais geral, $\operatorname{Aut}(Z_n)$ tem $\varphi(n)$ elementos, isomorfo ao grupo das unidades $(Z/nZ)^\times$.

## Automorfismos internos

A conjugação por um elemento fixo, $\iota_g(x) = gxg^{-1}$, é sempre um automorfismo, chamado interno. A aplicação $g \mapsto \iota_g$ é um homomorfismo de $G$ em $\operatorname{Aut}(G)$ cujo núcleo é $Z(G)$, de modo que os automorfismos internos formam um subgrupo isomorfo a $G/Z(G)$, e esse subgrupo é normal em $\operatorname{Aut}(G)$.
