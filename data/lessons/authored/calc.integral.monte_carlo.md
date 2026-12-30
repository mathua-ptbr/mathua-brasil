# Quadratura de Monte Carlo

A integração de Monte Carlo estima uma integral a partir de amostras aleatórias. Ela é útil quando o integrando é complicado, de dimensão alta ou conhecido apenas por meio de uma simulação.

## O estimador da média amostral

Para \(N\) amostras uniformes \(x_1,\dots,x_N\) em \([a,b]\), a estimativa é
\[
\int_a^b f(x)\,dx\approx\frac{b-a}{N}\sum_{i=1}^{N}f(x_i).
\]
O fator \(b-a\) converte uma altura média em uma área. A estimativa é não viesada, de modo que seu valor esperado é a integral verdadeira.

O erro diminui como \(1/\sqrt{N}\). Quatro vezes mais amostras reduzem o erro pela metade, o que é mais lento do que uma boa regra determinística em uma dimensão e muito melhor do que uma grade em dimensões altas.

## Estimando pi

Uma aplicação clássica estima \(\pi\). Sorteie pontos uniformemente no quadrado unitário e conte quantos caem dentro do quarto de círculo \(x^2+y^2\le1\). Se \(m\) de \(N\) pontos caem dentro, a área do quarto de círculo é aproximadamente \(m/N\), e
\[
\pi\approx\frac{4m}{N}.
\]
A estimativa é um número amostrado, não um valor exato. Relatá-la com três casas decimais só é honesto quando o tamanho da amostra é informado.

Amostras maiores reduzem a dispersão, mas o resultado ainda depende do sorteio aleatório particular. Duas execuções com o mesmo \(N\) podem diferir nos últimos dígitos.

## Erro padrão

A média amostral dos valores \(f(x_i)\) tem erro padrão
\[
\frac{s}{\sqrt{N}},
\]
em que \(s\) é o desvio padrão amostral. Essa quantidade mede a distância típica entre a estimativa e a integral verdadeira.

A fórmula explica a convergência lenta. Para ganhar mais uma casa decimal de precisão, o tamanho da amostra deve crescer por um fator de cerca de cem.
