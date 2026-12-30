# Instabilidade elástica e flambagem de colunas de Euler

Uma coluna esbelta de material elástico submetida à compressão pode perder a estabilidade antes que o material atinja sua tensão de escoamento. Em uma carga crítica, o ramo de equilíbrio reto bifurca-se para uma forma fletida, e a fórmula de Euler prevê essa carga a partir da rigidez à flexão e do comprimento efetivo. A flambagem é uma instabilidade elástica regida por um problema de autovalores de quarta ordem, e não por uma falha de resistência, de modo que depende fortemente das condições de contorno, da forma da seção transversal e do comprimento.

## Carga crítica de Euler para colunas biarticuladas

Para uma coluna ideal biarticulada de comprimento $L$, a carga crítica de Euler é
$$P_{\mathrm{cr}} = \frac{\pi^2 EI}{L^2}.$$
Com $E = 200\text{ GPa}$, $I = 100\text{ cm}^4 = 1,00\times10^{-6}\text{ m}^4$ e $L = 2,0\text{ m}$,
$$P_{\mathrm{cr}} = \frac{\pi^2(200\times10^9)(1,00\times10^{-6})}{(2,0)^2} = 4,93\times10^5\text{ N} = 493,48\text{ kN}.$$
A carga é inversamente proporcional ao quadrado do comprimento, de modo que dobrar o comprimento da coluna reduz a carga crítica a um quarto. A dedução pressupõe pequenas deformações antes da flambagem, elasticidade linear e apoios de pino ideais.

## Comprimento efetivo e condições de contorno

Colunas reais têm condições de contorno que alteram a forma flambada e o comprimento efetivo $KL$. Colunas engastada-livre, biarticulada, engastada-articulada e biengastada têm fatores de comprimento efetivo $K = 2,0$, 1,0, 0,70 e 0,50, respectivamente, na teoria ideal de Euler. A carga crítica escala como
$$P_{\mathrm{cr}} = \frac{\pi^2 EI}{(KL)^2}.$$
Para a mesma coluna de aço com $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$ e $L = 2\text{ m}$, uma coluna engastada-livre tem $K = 2,0$ e suporta $493,48/4 = 123,37\text{ kN}$, enquanto uma coluna biengastada com $K = 0,5$ suporta quatro vezes o valor da biarticulada, $1973,9\text{ kN}$. A restrição rotacional dos apoios, portanto, aumenta fortemente a capacidade de flambagem.

## Índice de esbeltez e tensão crítica

Para uma coluna circular maciça de raio $R$, o raio de giração satisfaz $r_g^2 = I/A = R^2/4$, logo $r_g = R/2$. Dividindo a carga de Euler pela área da seção transversal $A$, obtém-se a tensão crítica de flambagem
$$\sigma_{\mathrm{cr}} = \frac{\pi^2 E}{(L/r_g)^2} = \frac{\pi^2 E r_g^2}{L^2}.$$
Com $E = 200\text{ GPa}$, $R = 20\text{ mm}$ e $L = 2,0\text{ m}$, $r_g = 0,010\text{ m}$ e
$$\sigma_{\mathrm{cr}} = \frac{\pi^2(200\times10^9)(0,010)^2}{(2,0)^2} = 49,35\text{ MPa}.$$
Um índice de esbeltez $L/r_g$ maior reduz a tensão crítica; se a tensão crítica exceder a tensão de escoamento do material, a coluna escoa antes da flambagem elástica e a fórmula de Euler deixa de se aplicar.

## Definições e equações governantes

Considere uma coluna reta biarticulada de rigidez à flexão $EI$ e comprimento $L$ comprimida por uma carga axial $P$. Seja $v(x)$ uma pequena deflexão lateral a partir do estado reto. O momento fletor na seção $x$ devido à carga axial atuando através da excentricidade $v$ é $M(x) = -Pv(x)$ na convenção de sinais para curvatura positiva, e a flexão de Euler-Bernoulli fornece $EI\,v'' = M = -Pv$. Reorganizando, $v'' + (P/(EI))v = 0$ com condições de contorno $v(0) = v(L) = 0$ para extremidades articuladas. A solução geral é $v = A\sin(kx) + B\cos(kx)$ com $k^2 = P/(EI)$. A condição de contorno em $x = 0$ força $B = 0$; em $x = L$, $A\sin(kL) = 0$. Um modo flambado não trivial $A \ne 0$ exige $kL = n\pi$ para $n$ inteiro positivo. A menor carga corresponde a $n = 1$, resultando em $P_{\mathrm{cr}} = \pi^2 EI/L^2$. Para outras condições de contorno, as condições de contorno alteram o comprimento efetivo $KL$ da meia-onda: engastada-engastada tem pontos de inflexão em $L/4$ e $3L/4$, resultando em comprimento efetivo $L/2$; engastada-livre comporta-se como uma coluna biarticulada de comprimento $2L$; engastada-articulada tem comprimento efetivo próximo de $0,7L$ a partir da equação de autovalores transcendente $\tan(kL) = kL$. O índice de esbeltez $\lambda_s = L/r_g$ com $r_g^2 = I/A$ reúne a geometria na tensão crítica $\sigma_{\mathrm{cr}} = \pi^2 E/\lambda_s^2$.

## Dedução

Substitua $v(x)$ na equação de viga de quarta ordem $EI\,v'''' + P v'' = 0$, que decorre de derivar duas vezes a relação de momento e usar $V = -Pv'$ da projeção da força axial. Suponha $v = e^{mx}$, obtendo $m^2(EI m^2 + P) = 0$. As quatro raízes são $m = 0$ (dupla) e $m = \pm i\sqrt{P/(EI)}$, de modo que $v = C_1 + C_2 x + C_3\sin(kx) + C_4\cos(kx)$ com $k = \sqrt{P/(EI)}$. Aplicando as condições biarticuladas $v(0) = v''(0) = 0$ e $v(L) = v''(L) = 0$, eliminam-se $C_1$, $C_4$ e o termo linear a menos de translação rígida, restando $C_3\sin(kL) = 0$. O menor $k$ não nulo é $\pi/L$, resultando em $P_{\mathrm{cr}} = \pi^2EI/L^2$ e forma flambada $v \propto \sin(\pi x/L)$. Para uma seção circular maciça, $I = \pi R^4/4$ e $A = \pi R^2$, logo $r_g^2 = I/A = R^2/4$. Substituindo em $P_{\mathrm{cr}}/A$, obtém-se $\pi^2 E R^2/(4L^2)$, que é $\pi^2E r_g^2/L^2$.

## Exemplo resolvido

Uma coluna de aço com $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$ e comprimento $2\text{ m}$ é articulada em ambas as extremidades. Determine sua carga crítica, sua carga crítica com extremidades engastada-livre e a tensão crítica para uma coluna circular maciça de raio $20\text{ mm}$ e comprimento $2\text{ m}$.
1. Rigidez à flexão: $I = 100\times10^{-8} = 1,00\times10^{-6}\text{ m}^4$, $EI = 2,00\times10^5\text{ N m}^2$.
2. Carga crítica biarticulada: $P_{cr} = \pi^2 EI/L^2 = \pi^2(2,00\times10^5)/4 = 493,48\text{ kN}$.
3. Engastada-livre com $K = 2$: $P_{cr} = 493,48/4 = 123,37\text{ kN}$.
4. Raio de giração da coluna circular: $r_g = R/2 = 0,010\text{ m}$.
5. Tensão crítica: $\sigma_{cr} = \pi^2(200\times10^9)(0,010)^2/(2,0)^2 = 49,35\text{ MPa}$.
Se a tensão de escoamento fosse 35 MPa, essa coluna escoaria antes de atingir a tensão crítica elástica.

## Contraexemplo

Uma coluna curta e robusta, com comprimento igual ao seu diâmetro, tem, pela fórmula de Euler, uma tensão crítica enorme, de vários gigapascais, muito acima da resistência do material. Na realidade, a coluna escoa ou se esmaga em sua tensão de escoamento à compressão, de modo que a fórmula de Euler não descreve seu modo de falha; a flambagem elástica aplica-se apenas a colunas esbeltas com tensão abaixo do escoamento. Outro contraexemplo é uma coluna com imperfeição inicial ou excentricidade de carga: ela se deflete desde o início e falha por amplificação da resposta à flexão, e não por uma bifurcação abrupta em $P_{\mathrm{cr}}$. Ignorar imperfeições superestima a carga segura próxima ao valor de Euler.

## Erro comum

Usar o diâmetro onde deveria entrar o raio em $I = \pi R^4/4$ de uma coluna circular gera erro de um fator de dezesseis na carga crítica. Esquecer o quadrado em $(KL)^2$ ou usar o fator de comprimento efetivo como multiplicador da carga em vez do comprimento também corrompe o resultado. Por fim, aplicar a fórmula biarticulada a uma coluna engastada-livre sem o fator $K = 2$ superestima sua capacidade de flambagem por um fator de quatro.

## Conceitos relacionados

Esta aula baseia-se na flexão de vigas de Euler-Bernoulli e em problemas de autovalores de valor de contorno. Ela fornece a base para curvas de dimensionamento de colunas, flambagem inelástica e análise de estabilidade estrutural.
