# Aplicações Injetoras, Sobrejetoras e Invertíveis

**Três propriedades:** Uma aplicação linear $T: V \to W$ é injetora quando $T(u) = T(v)$ implica $u = v$, sobrejetora quando todo vetor de $W$ é atingido, e invertível quando existe uma aplicação inversa linear. Para espaços de dimensão finita, as três estão ligadas pela dimensão.

## Três propriedades de uma aplicação linear

A injetividade é uma afirmação sobre o núcleo: $T$ é injetora exatamente quando $\ker T = \{0\}$. A sobrejetividade é uma afirmação sobre a imagem: $T$ é sobrejetora exatamente quando $\operatorname{im} T = W$. Uma aplicação invertível deve ser ambas, e sua inversa é automaticamente linear.

## Resolvido: uma aplicação que não pode ser injetora

1. Tome uma aplicação linear $T: \mathbb{R}^3 \to \mathbb{R}^2$.
2. Seu posto é no máximo a dimensão do contradomínio, logo o posto é no máximo 2.
3. O teorema do posto e da nulidade dá nulidade pelo menos $3 - 2 = 1$, então o núcleo contém um vetor não nulo e $T$ não é injetora.

A mesma contagem mostra que uma aplicação $\mathbb{R}^2 \to \mathbb{R}^3$ não pode ser sobrejetora.

## O atalho da matriz quadrada

Quando o domínio e o contradomínio têm a mesma dimensão finita $n$, injetora, sobrejetora e invertível são equivalentes. Um núcleo trivial dá posto $n$, e uma aplicação de posto $n$ partindo de um espaço de dimensão $n$ atinge tudo. Para uma matriz quadrada, isso também é a afirmação de que o determinante é não nulo, e a inversa é representada pela matriz inversa.
