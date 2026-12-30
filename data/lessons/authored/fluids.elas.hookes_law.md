# Elasticidade linear isotrópica e lei de Hooke

Em um sólido elástico linear, a tensão é proporcional à deformação para deformações suficientemente pequenas, e a proporcionalidade é isotrópica quando o material não tem direção preferencial. A lei de Hooke na tração uniaxial relaciona a tensão axial à deformação axial por meio do módulo de Young, no cisalhamento por meio do módulo de cisalhamento e na compressão hidrostática por meio do módulo volumétrico. Esses três módulos descrevem diferentes estados de tensão do mesmo material isotrópico e estão ligados pelo coeficiente de Poisson.

## Tensão uniaxial e deformação axial

Para uma barra prismática em tração uniaxial com tensão axial $\sigma$ e pequena deformação axial $\varepsilon = \Delta L/L$, a lei de Hooke é $\sigma = E\varepsilon$. Com $E = 200\text{ GPa}$, comprimento original $L = 500\text{ mm}$ e alongamento $\Delta L = 100\,\mu\text{m} = 0,100\text{ mm}$, $\varepsilon = 0,100/500 = 2,00\times10^{-4}$. A tensão axial é
$$\sigma = E\varepsilon = (200\times10^9)(2,00\times10^{-4}) = 40,0\text{ MPa}.$$
A contração lateral é regida pelo coeficiente de Poisson e não entra diretamente nessa relação uniaxial.

## Lei de Hooke no cisalhamento

Para cisalhamento puro, a tensão de cisalhamento é proporcional à deformação de cisalhamento: $\tau = G\gamma$, em que o módulo de cisalhamento é $G = E/[2(1+\nu)]$ para um sólido elástico isotrópico. Com $E = 200\text{ GPa}$, $\nu = 0,30$ e $\gamma = 0,0005$, $G = 200/[2(1,30)] = 76,92\text{ GPa}$ e
$$\tau = G\gamma = (76,92\times10^9)(0,0005) = 38,46\text{ MPa}.$$
A deformação de cisalhamento $\gamma$ é adimensional e igual à distorção angular em radianos. O módulo de cisalhamento é sempre menor que o módulo de Young para um material isotrópico estável com coeficiente de Poisson positivo.

## Deformação volumétrica e módulo volumétrico

Sob pressão hidrostática $p$, um material varia de volume com deformação volumétrica $\varepsilon_v = \Delta V/V = -p/K$, em que $K$ é o módulo volumétrico. Com volume inicial $V_0 = 20\text{ L}$, aumento de pressão $p = 10\text{ MPa}$ e $K = 100\text{ GPa}$, a compressão fracionária é $10\times10^6/100\times10^9 = 1,00\times10^{-4}$, de modo que o módulo da redução de volume é
$$\Delta V = V_0\frac{p}{K} = 20\text{ L}\times 10^{-4} = 0,0020\text{ L} = 2,00\text{ mL}.$$
Para um sólido elástico isotrópico, $K = E/[3(1-2\nu)]$, que diverge quando $\nu\to 0,5$ no limite incompressível.

## Definições e equações governantes

Para um sólido elástico linear isotrópico, a lei de Hooke generalizada relaciona o tensor de tensões simétrico $\sigma_{ij}$ e o tensor de deformações infinitesimais simétrico $\varepsilon_{ij}$ por $\sigma_{ij} = \lambda\varepsilon_{kk}\delta_{ij} + 2\mu\varepsilon_{ij}$, com os parâmetros de Lamé $\lambda$ e $\mu$. O módulo de Young $E$, o coeficiente de Poisson $\nu$, o módulo de cisalhamento $G = \mu$ e o módulo volumétrico $K$ decorrem de $\mu = E/[2(1+\nu)]$, $\lambda = E\nu/[(1+\nu)(1-2\nu)]$ e $K = \lambda + 2\mu/3 = E/[3(1-2\nu)]$. A tração uniaxial tem apenas $\sigma_{11} = \sigma$ e tensões laterais nulas; invertendo a relação isotrópica, obtém-se $\varepsilon_{11} = \sigma/E$, logo $\sigma = E\varepsilon_{11}$. O cisalhamento puro tem apenas $\sigma_{12} = \tau$ e fornece $\gamma_{12} = 2\varepsilon_{12} = \tau/G$. A pressão hidrostática $\sigma_{ij} = -p\delta_{ij}$ fornece $\varepsilon_{kk} = -p/K$, de modo que a variação de volume é $\Delta V/V = -p/K$. A estabilidade exige $G > 0$ e $K > 0$, portanto $-1 < \nu < 0,5$.

## Dedução

Na tração uniaxial, faça $\sigma_{22} = \sigma_{33} = \sigma_{12} = \sigma_{13} = \sigma_{23} = 0$ e resolva a lei isotrópica inversa $\varepsilon_{11} = [\sigma_{11} - \nu(\sigma_{22}+\sigma_{33})]/E = \sigma_{11}/E$. A deformação é $\Delta L/L_0$, então o alongamento $\Delta L$ fornece a tensão $E\Delta L/L_0$. Para cisalhamento puro, substitua o tensor de deformações com apenas $\varepsilon_{12} = \varepsilon_{21} = \gamma/2$; a componente desviadora da tensão é $2\mu\varepsilon_{12} = \mu\gamma = G\gamma$. Para compressão hidrostática, a contração de $\sigma_{ij} = -p\delta_{ij}$ com a matriz de complacência fornece $\varepsilon_{kk} = (-p)(1-2\nu)/E = -p/K$; multiplicando pelo volume inicial, obtém-se a variação absoluta de volume.

## Exemplo resolvido

Uma barra de aço com $E = 200\text{ GPa}$, comprimento $500\text{ mm}$ e alongamento $100\,\mu\text{m}$ suporta qual tensão? Um sólido com $E = 200\text{ GPa}$ e $\nu = 0,30$ sofre deformação de cisalhamento 0,0005; qual tensão de cisalhamento resulta? Um volume de fluido de $20\text{ L}$ com $K = 100\text{ GPa}$ é comprimido por $10\text{ MPa}$; qual variação de volume ocorre?
1. Deformação axial: $\varepsilon = 0,100\text{ mm}/500\text{ mm} = 2,00\times10^{-4}$.
2. Tensão axial: $\sigma = (200\times10^9)(2,00\times10^{-4}) = 40,0\text{ MPa}$.
3. Módulo de cisalhamento: $G = 200/[2(1,30)] = 76,92\text{ GPa}$, logo $\tau = G(0,0005) = 38,46\text{ MPa}$.
4. Variação de volume: $\Delta V = V_0 p/K = 20 \times 10/100000 = 0,0020\text{ L} = 2,00\text{ mL}$.
Todas as deformações estão abaixo de $10^{-3}$, então a aproximação elástica linear é consistente.

## Contraexemplo

Um elástico com $E$ muito pequeno se estica de forma não linear em grandes alongamentos; aplicar $\sigma = E\varepsilon$ além da pequena deformação fornece uma tensão muito abaixo dos valores medidos e ignora o enrijecimento por alinhamento das cadeias. A lei de Hooke linear não é um contraexemplo à própria elasticidade, mas ao seu uso irrestrito fora da pequena deformação. Outro contraexemplo é um material com $\nu = 0,5$ exatamente incompressível: $K = E/[3(1-2\nu)]$ diverge, de modo que prescrever a pressão hidrostática determina uma pressão como multiplicador de Lagrange, e não uma variação de volume finita.

## Erro comum

Esquecer de converter o alongamento de micrômetros para milímetros antes de dividir pelo comprimento produz deformações erradas por um fator de mil. No cisalhamento, confundir a deformação tensorial $\varepsilon_{xy}$ com a deformação de cisalhamento de engenharia $\gamma_{xy} = 2\varepsilon_{xy}$ reduz à metade ou dobra a tensão calculada. Por fim, usar $K = E/(3(1-2\nu))$ com radianos ou porcentagens em vez de um coeficiente de Poisson adimensional corrompe o denominador.

## Conceitos relacionados

Esta aula se apoia em Modelagem constitutiva e indiferença ao referencial e em Tensores de deformação finita e infinitesimal. Ela fornece a base para os parâmetros de Lamé, as velocidades de onda isotrópicas e a energia de deformação elástica.
