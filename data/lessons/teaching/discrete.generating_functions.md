# Funções geradoras

**Função geradora ordinária:** Para uma sequência $(a_n)$, $A(x)=\sum_{n\ge0}a_nx^n$. A convolução $c_n=\sum_k a_kb_{n-k}$ é exatamente a extração de coeficientes do produto $C(x)=A(x)B(x)$. A função geradora **exponencial** $E(x)=\sum a_nx^n/n!$ desempenha o mesmo papel para estruturas rotuladas, em que os produtos dão convolução binomial.

## Resolvido: $1/(1-x)$ contém todos os uns

Multiplique $(1-x)(1+x+x^2+\cdots)$:
1. $x^k-x^{k+1}$ telescopa: toda potência se cancela, exceto o 1 inicial.
2. Logo $(1-x)\sum_{n\ge0}x^n=1$, ou seja, $\sum_{n\ge0}x^n=1/(1-x)$.
3. Todo coeficiente é 1, coincidindo com a sequência constante $a_n=1$.

Assim, $1/(1-x)$ é a função geradora ordinária de $(1,1,1,\dots)$, e um deslocamento dá $x^k/(1-x)$ para a sequência que começa com $k$ zeros.

## Resolvido: forma fechada de Fibonacci

Seja $A(x)=\sum_{n\ge0}a_nx^n$ com $a_0=0$, $a_1=1$, $a_n=a_{n-1}+a_{n-2}$:
1. $A-xA-x^2A$ elimina toda a relação de recorrência, deixando apenas o termo $a_1$: $A(x)-xA(x)-x^2A(x)=x$.
2. Resolva: $A(x)=x/(1-x-x^2)$.
3. Expanda: $x+x^2+2x^3+3x^4+5x^5+\cdots$, e os coeficientes $0,1,1,2,3,5,\dots$ são os números de Fibonacci.

Assim, uma recorrência linear se transforma em uma única equação algébrica para $A(x)$, e a expansão em série lê a sequência de volta.

## Ordinária versus exponencial

Para classes não rotuladas, use produtos ordinários; para as rotuladas, divida por fatoriais primeiro. O produto $E(x)=e^x\cdot e^x$ tem coeficientes $\sum_k\binom{n}{k}=2^n$: escolher quais $k$ dos $n$ rótulos vão para a esquerda é convolução binomial. Em geral, as funções geradoras ordinárias se multiplicam por convolução, e as exponenciais por convolução binomial.
