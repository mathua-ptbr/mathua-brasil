# Quadratura de Gauss-Legendre

A quadratura de Gauss-Legendre escolhe nós e pesos para integrar polinômios exatamente. Uma regra de \(n\) pontos é exata para todo polinômio de grau no máximo \(2n-1\).

## A regra de dois pontos

No intervalo \([-1,1]\), a regra de dois pontos é
\[
\int_{-1}^{1}f(x)\,dx\approx f\left(-\frac{1}{\sqrt3}\right)+f\left(\frac{1}{\sqrt3}\right).
\]
Os nós são simétricos e os pesos são ambos 1. A regra é exata para polinômios até o grau 3.

Para usar outro intervalo, escale os nós pelo semicomprimento e multiplique toda a regra pelo semicomprimento. Em \([-a,a]\), os nós passam a ser \(\pm a/\sqrt3\) e cada peso passa a ser \(a\).

Para \(f(x)=x^2\) em \([-a,a]\), cada nó contribui com \(a^3/3\), então a regra retorna \(2a^3/3\), que é a integral exata.

## A regra de três pontos

A regra de três pontos acrescenta o nó central:
\[
\int_{-1}^{1}f(x)\,dx\approx\frac59 f\left(-\sqrt{\frac35}\right)+\frac89 f(0)+\frac59 f\left(\sqrt{\frac35}\right).
\]
Os pesos somam 2, o comprimento do intervalo. A regra é exata para polinômios até o grau 5.

Para \(f(x)=x^4\) em \([-a,a]\), o termo central se anula e cada nó externo contribui com \(a^5/5\). A regra retorna \(2a^5/5\). Seria necessária uma regra de quatro pontos para integrar \(x^6\) exatamente.

## Mudança de intervalo

Toda regra é enunciada em \([-1,1]\) e deslocada por uma substituição afim. Se o intervalo desejado é \([a,b]\), o ponto médio é \((a+b)/2\) e o semicomprimento é \((b-a)/2\).

Os nós são o ponto médio mais o semicomprimento vezes os nós padrão. Cada peso é multiplicado pelo semicomprimento. Essa escala preserva o grau de exatidão.

Para uma função linear, a regra de dois pontos retorna a integral exata, porque a regra do ponto médio e a regra do trapézio coincidem em uma reta. Para uma função quadrática, ela também retorna a integral exata, o que é o primeiro ganho não trivial em relação à regra do trapézio.
