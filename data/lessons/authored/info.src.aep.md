# Propriedade de equipartição assintótica

A propriedade de equipartição assintótica diz que, para uma fonte iid, a probabilidade de uma sequência longa típica é aproximadamente dois elevado a menos n vezes a entropia. Ela explica por que essencialmente todos os resultados longos carregam a mesma informação e por que apenas cerca de dois elevado a nH sequências típicas importam.

## Sequências típicas e a AEP

Sejam $X_1,\dots,X_n$ iid com entropia finita $H(X)$ em bits. Defina a autoinformação de uma sequência $x^n$ por $\iota(x^n)=-\log_2 p(x^n)=\sum_{i=1}^n -\log_2 p(x_i)$. A lei fraca dos grandes números fornece
$$-\frac1n\log_2 p(X^n)\to H(X)\quad\text{em probabilidade},$$
que é a propriedade de equipartição assintótica. Consequentemente, o conjunto das sequências com $|-(1/n)\log_2 p(x^n)-H(X)|\le\epsilon$ tem probabilidade tendendo a um. Símbolos com $p(x)=0$ nunca ocorrem e são excluídos do suporte.

## Autoinformação e tamanho do conjunto típico

A AEP diz que uma sequência típica tem probabilidade aproximadamente $2^{-nH}$ e autoinformação aproximadamente $nH$ bits. Contar quantas dessas sequências cabem dentro da probabilidade total um dá um conjunto típico de tamanho aproximadamente $2^{nH}$. Mais precisamente, para $n$ suficientemente grande o conjunto típico satisfaz probabilidade pelo menos $1-\epsilon$, cada membro tem probabilidade em $[2^{-n(H+\epsilon)},2^{-n(H-\epsilon)}]$ e o tamanho fica entre $(1-\epsilon)2^{n(H-\epsilon)}$ e $2^{n(H+\epsilon)}$. A taxa exponencial $H$ é o que a codificação de fonte explora.

## Entropia empírica e estimativas de comprimento finito

Para uma sequência binária de comprimento $n$ com $k$ uns, a fração empírica é $k/n$ e a estimativa de entropia empírica é $h_2(k/n)$. O expoente do conjunto típico nesse tipo é $n h_2(k/n)$ bits, que é o logaritmo do tamanho da classe de tipo a menos de fatores polinomiais. Quando a fração empírica difere do parâmetro verdadeiro da fonte, o expoente é governado, em vez disso, por uma divergência KL, tema do teorema de Sanov.

## Dedução

Para uma fonte iid, a autoinformação da sequência é uma soma de termos iid, $\iota(x^n)=\sum_{i=1}^n-\log_2 p(x_i)$, com média $nH(X)$. A lei fraca dos grandes números fornece $-\frac1n\log_2 p(X^n)\to H(X)$ em probabilidade, então com alta probabilidade $2^{-n(H+\epsilon)}\le p(x^n)\le2^{-n(H-\epsilon)}$. Somando a cota inferior sobre o conjunto típico e usando que a probabilidade total é no máximo um, limita-se seu tamanho superiormente por $2^{n(H+\epsilon)}$; a cota inferior correspondente usa $\Pr(A_\epsilon^{(n)})\ge1-\epsilon$ e a cota superior de probabilidade.

## Exemplo resolvido

Tome uma sequência binária de comprimento $n=8$ com $k=2$ uns. Sua fração empírica é $1/4$, então a entropia empírica é
$$h_2(1/4)=-\tfrac14\log_2\tfrac14-\tfrac34\log_2\tfrac34=0,811278\text{ bits}.$$
Multiplicando pelo comprimento do bloco, obtém-se o expoente do conjunto típico $n h_2(k/n)=8\cdot 0,811278=6,490225$ bits. Para comparação, o número de tais sequências é $\binom{8}{2}=28$ e $\log_2 28=4,807355$ bits, enquanto o expoente da classe de tipo completa vezes um fator polinomial é maior. Para uma fonte iid uniformemente distribuída em 4 símbolos com $H=2$ bits, uma sequência típica de comprimento 5 carrega cerca de $5\cdot 2=10$ bits de autoinformação.

## Contraexemplo

A AEP exige estacionariedade e ergodicidade no caso estacionário geral. Considere uma fonte não ergódica que, com probabilidade $1/2$, emite a sequência constante $000\dots$ e, com probabilidade $1/2$, emite $111\dots$. A entropia de um único símbolo é $H(X)=1$ bit, mas uma sequência longa realizada tem probabilidade $1/2$ e autoinformação 1 bit, então $(1/n)\log_2 p(X^n)\to 0$ em vez de $-1$. A entropia empírica concentra-se em 0, não em $H(X)=1$.

### Erro comum

Um erro comum é afirmar que toda sequência de comprimento $n$ tem probabilidade $2^{-nH}$ ou que o conjunto típico contém todas as sequências com probabilidade acima de algum limiar fixo. A AEP descreve um conjunto cuja probabilidade total tende a um e cujos membros têm probabilidades dentro de uma janela exponencial de $2^{-nH}$; sequências atípicas ainda existem, embora sua probabilidade total se anule.

## Conceitos relacionados

Esta lição segue a taxa de entropia de processos estacionários e leva a conjuntos típicos, ao método dos tipos e à codificação de fonte universal.
