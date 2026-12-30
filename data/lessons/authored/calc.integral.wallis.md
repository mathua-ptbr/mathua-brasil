# Integrais de Wallis

As integrais de Wallis são os momentos das potências do seno no quarto de período. Elas satisfazem uma recorrência de dois termos e têm formas fechadas separadas para potências ímpares e pares.

## Potências ímpares

Defina
\[
W_n=\int_0^{\pi/2}\sin^n x\,dx.
\]
Para \(n=2m+1\) ímpar,
\[
W_{2m+1}=\frac{2\cdot4\cdots 2m}{1\cdot3\cdots(2m+1)}.
\]
O produto contém os números pares até \(2m\) e os números ímpares até \(2m+1\). Cada fator é um número racional, então a resposta é racional.

Os primeiros valores são \(W_1=1\), \(W_3=2/3\), \(W_5=8/15\) e \(W_7=16/35\). A sequência decresce em direção a zero.

## Potências pares

Para \(n=2m\) par,
\[
W_{2m}=\frac{\pi}{2}\cdot\frac{1\cdot3\cdots(2m-1)}{2\cdot4\cdots 2m}.
\]
A resposta é um múltiplo racional de \(\pi\). O coeficiente é o produto dos números ímpares dividido pelo produto dos números pares, com um fator extra \(1/2\).

Os primeiros coeficientes são \(1/2\), \(3/8\), \(5/16\) e \(35/128\). Eles decrescem em direção a zero, e os produtos estão relacionados aos coeficientes binomiais centrais.

## A recorrência

A integração por partes fornece
\[
W_n=\frac{n-1}{n}W_{n-2}
\]
para \(n\ge2\). A recorrência conecta potências da mesma paridade, então as famílias ímpar e par são calculadas separadamente.

A recorrência também prova que \(W_n\) decresce com \(n\) e que a razão \(W_{2m}/W_{2m+1}\) tende a 1. Esse limite é o produto de Wallis para \(\pi\).
