# Anéis de Polinômios e Extensões de Corpos

**Anel de polinômios:** Para um anel $R$, $R[x]$ é o conjunto dos polinômios com coeficientes em $R$, somados e multiplicados da maneira usual. Quando $R$ é um corpo, $R[x]$ se comporta como os inteiros: é um DIP, de modo que todo ideal é principal e cada quociente é controlado por um único polinômio.

## Ideais por avaliação

A aplicação "avaliar em 0" leva $R[x]$ sobre $R$; seu núcleo é $(x)$, os polinômios com termo constante nulo. Assim, $R[x]/(x)\cong R$: quocientar por $(x)$ apenas faz $x=0$ em toda parte.

## Resolvido: R[x]/(x^2+1) é C

Tome duas classes laterais e multiplique-as:
1. $(a+bx)+(x^2+1)$ vezes $(c+dx)+(x^2+1)$ dá $ac+(ad+bc)x+bd\,x^2$.
2. Reduza com $x^2=-1$: $(ac-bd)+(ad+bc)x$.
3. Compare com $(a+bi)(c+di)=(ac-bd)+(ad+bc)i$, escrituração idêntica. A classe de $x$ se comporta exatamente como $i$.

Portanto, $x^2+1$, irredutível sobre $\mathbb R$, gera um ideal maximal, e o quociente é um corpo: $\mathbb R[x]/(x^2+1)\cong\mathbb C$.

## Resolvido: adjunção de uma raiz quadrada

Em $\mathbb Q[x]/(x^2-2)$, a classe de $x$ tem quadrado igual a 2, então se comporta como $\sqrt2$: o quociente é $\mathbb Q(\sqrt2)$. Todo elemento é $a+bx$ com $a,b\in\mathbb Q$, um $\mathbb Q$-espaço vetorial de dimensão 2. Em geral, um $p(x)$ irredutível de grau $n$ dá uma extensão de dimensão $n$.

## Quando o quociente não é um corpo

$x^2$ não é irredutível, então $(x^2)$ não é maximal: em $\mathbb R[x]/(x^2)$ a classe de $x$ é não nula, mas tem quadrado nulo, um divisor de zero. Módulo redutível dá divisores de zero, então o quociente não é um corpo.
