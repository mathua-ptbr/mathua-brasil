# Aproximação de Stirling

## A aproximação

A aproximação de Stirling é \(n! \approx \sqrt{2\pi n}\,(n/e)^n\). Em \(n = 10\) os fatores são 7,9267 e 453999, dando cerca de 3.598.700 contra o valor exato 3.628.800. O erro relativo é inferior a um por cento e diminui conforme \(n\) cresce, de modo que a fórmula é uma ferramenta para \(n\) grande.

## De onde vêm as constantes

A constante \(\sqrt{2\pi}\) vem do coeficiente binomial central, onde o produto de Wallis fornece o fator \(\pi\). O \(1/e\) vem da comparação de fatoriais consecutivos: a razão \((n+1)!/n! = n+1\) deve coincidir com a razão da aproximação, o que força a base \(e\). A primeira correção é um fator \(1 + 1/(12n)\), cerca de 0,0083 em \(n = 10\).

## Contando algarismos

As contagens de algarismos decorrem dos logaritmos. O número de algarismos de \(n!\) é um a mais que o piso de \(\log_{10}(n!)\). Stirling fornece \(n\log_{10}(n/e) + \frac{1}{2}\log_{10}(2\pi n)\). Em \(n = 100\) isso é \(156,57 + 1,40 = 157,97\), então \(100!\) tem 158 algarismos. A contagem exata concorda.

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
