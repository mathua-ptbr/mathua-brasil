# Integrais de Fresnel

As integrais de Fresnel descrevem a amplitude de uma onda difratada. Elas são definidas por integrais oscilatórias cujos limites no infinito são finitos.

## A integral do cosseno

A integral de Fresnel do cosseno é
\[
C(x)=\int_0^x\cos\left(\frac{\pi t^2}{2}\right)dt.
\]
O integrando oscila mais rapidamente à medida que \(t\) cresce. As oscilações se cancelam, então \(C(x)\) se aproxima de \(1/2\) quando \(x\to\infty\).

Para \(x\) pequeno, o integrando é próximo de 1 e \(C(x)\) é próximo de \(x\). A primeira correção é negativa e de ordem \(x^5\), e é por isso que o gráfico se curva abaixo da reta \(y=x\).

## A integral do seno

A integral de Fresnel do seno é
\[
S(x)=\int_0^x\sin\left(\frac{\pi t^2}{2}\right)dt.
\]
Ela também se aproxima de \(1/2\) no infinito. Próximo de zero, o integrando se comporta como \(\pi t^2/2\), então \(S(x)\) cresce como \(\pi x^3/6\).

As duas integrais são as componentes da espiral de Cornu. Um ponto sobre a espiral tem coordenadas \((C(x),S(x))\), e a espiral gira em direção a \((1/2,1/2)\).

## Coeficientes de Maclaurin

Substituindo a série do cosseno e integrando termo a termo, obtém-se
\[
C(x)=\sum_{n=0}^{\infty}\frac{(-1)^n(\pi/2)^{2n}x^{4n+1}}{(2n)!(4n+1)}.
\]
O coeficiente de \(x^{4n+1}\) é a fração exibida. Para \(n=0\), ele é 1; para \(n=1\), é \(-\pi^2/40\); e os sinais se alternam.

Os valores numéricos desta aula são aproximações obtidas somando a série por termos suficientes. A série converge para todo \(x\), mas o número de termos úteis cresce com \(x\).
