# Resto de Taylor e cotas de erro

Um polinômio de Taylor aproxima uma função perto de um ponto. O resto mede o que o polinômio deixa de fora, e uma cota de erro diz quão grande esse resto pode ser.

## O termo do resto

Escreva \(f(x)=P_n(x)+R_n(x)\), em que \(P_n\) é o polinômio de Taylor de grau \(n\) em \(a\). O resto \(R_n(x)\) é a diferença exata entre a função e o polinômio. Ele não é o mesmo que o próximo termo da série, embora o próximo termo muitas vezes forneça uma estimativa útil.

Para \(f(x)=e^x\) em \(a=0\), o polinômio de grau dois é \(1+x+x^2/2\). Em \(x=1\) ele dá 2,5, enquanto \(e\) é aproximadamente 2,718, então o resto é aproximadamente 0,218.

## Limitando o resto

A forma de Lagrange diz que, para algum ponto \(c\) entre \(a\) e \(x\), \(R_n(x)=f^{(n+1)}(c)(x-a)^{n+1}/(n+1)!\). Se \(|f^{(n+1)}|\le M\) no intervalo, então \(|R_n(x)|\le M|x-a|^{n+1}/(n+1)!\).

Para \(e^x\) em \([0,1]\), a derivada é sempre \(e^x\), então \(M=e\). A cota de grau quatro em \(x=1\) é \(e/5!\), aproximadamente 0,0227. Um intervalo maior ou um grau menor dá uma cota mais fraca.

## Escolhendo termos suficientes

Para garantir um erro abaixo de uma tolerância, escolha \(n\) de modo que a cota seja menor que a tolerância. Para \(e^x\) em \([0,1]\), a cota é \(e/(n+1)!\). Em \(n=5\) ela é aproximadamente 0,0038, e em \(n=6\) é aproximadamente 0,00054.

Para uma série alternada que satisfaz as condições de Leibniz, o resto é limitado pelo primeiro termo omitido. Esse teste costuma ser mais preciso que uma cota geral de Taylor, mas só se aplica quando a série é alternada e seus termos decrescem até zero.
