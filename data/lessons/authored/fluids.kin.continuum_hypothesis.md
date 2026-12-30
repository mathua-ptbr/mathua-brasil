# Hipótese do contínuo e número de Knudsen

A hipótese do contínuo substitui as moléculas discretas por campos suaves de densidade, velocidade, pressão e temperatura. Ela se justifica quando o livre caminho médio molecular $\lambda$ é muito menor que o comprimento macroscópico $L$ ao longo do qual esses campos variam. A razão entre eles, o número de Knudsen $Kn = \lambda/L$, decide se as equações de Navier-Stokes descrevem o gás diretamente, se uma condição de contorno com deslizamento é necessária ou se a teoria cinética molecular deve ser usada.

## Livre caminho médio a partir da teoria cinética

Para um gás rarefeito de moléculas esféricas com diâmetro $d$, temperatura $T$ e pressão $p$, a teoria cinética fornece a distância média percorrida entre colisões como
$$\lambda = \frac{k_B T}{\sqrt{2}\,\pi d^2 p},$$
onde $k_B = 1{,}380649\times 10^{-23}\text{ J/K}$. A fórmula pressupõe colisões binárias isoladas em um gás rarefeito com $d \ll \lambda$. Ela diminui com a pressão e aumenta com a temperatura. Para o ar a $T = 300\text{ K}$, $p = 100\text{ kPa}$ e $d = 0{,}30\text{ nm}$, o livre caminho médio é $103{,}59\text{ nm}$.

## Regimes do número de Knudsen

O número de Knudsen adimensional compara o livre caminho médio ao comprimento característico do corpo ou do canal:
$$Kn = \frac{\lambda}{L}.$$
O regime contínuo é geralmente tomado como $Kn < 0{,}01$, o regime de escoamento com deslizamento cobre aproximadamente $0{,}01 < Kn < 0{,}1$, o regime de transição cobre $0{,}1 < Kn < 10$ e o escoamento livre molecular ocorre para $Kn > 10$. Por exemplo, um livre caminho médio de $100\text{ nm}$ ao longo de um corpo de comprimento $100\,\mu\text{m}$ fornece $Kn = 10^{-3}$, seguramente dentro do regime contínuo.

## Pressão de ruptura do contínuo

Invertendo a fórmula do livre caminho médio, obtém-se a pressão na qual um número de Knudsen escolhido é atingido pela primeira vez:
$$p = \frac{k_B T}{\sqrt{2}\,\pi d^2\, Kn\, L}.$$
Reduzir a pressão aumenta $\lambda$ e eventualmente leva um gás para fora do regime contínuo. Para o ar com $d = 0{,}30\text{ nm}$, $T = 300\text{ K}$, $L = 0{,}10\text{ m}$ e $Kn = 0{,}01$, a pressão de ruptura é $10{,}36\text{ Pa}$, cerca de $1{,}0e-04$ de uma atmosfera. A hipótese do contínuo, portanto, falha em densidades muito baixas mesmo para um corpo em escala de laboratório.

## Definições e equações governantes

A descrição do contínuo baseia-se em quatro campos definidos em cada ponto: densidade $\rho(\mathbf{x},t)$, velocidade $\mathbf{u}(\mathbf{x},t)$, pressão $p(\mathbf{x},t)$ e energia interna específica $e(\mathbf{x},t)$. O volume de controle contendo muitas moléculas deve satisfazer $Kn = \lambda/L \ll 1$, de modo que as médias sobre as colisões moleculares variem suavemente no espaço e no tempo. O número de Knudsen é formado a partir de $\lambda = k_B T/(\sqrt{2}\pi d^2 p)$ e de $L$, a menor escala geométrica ou de escoamento. O escoamento contínuo usa contornos sem deslizamento; o regime com deslizamento acrescenta um salto de velocidade proporcional a $\lambda\,\partial u/\partial n$.

## Dedução

Considere um gás em equilíbrio à temperatura $T$ e pressão $p$. A densidade numérica do gás ideal é $n = p/(k_B T)$ e a seção de choque de colisão de esferas de diâmetro $d$ é $\sigma = \pi d^2$. Uma molécula movendo-se com velocidade relativa $\sqrt{2}\bar c$ varre um cilindro de volume $\sqrt{2}\pi d^2 \bar c\,\Delta t$; dividindo pelo número de colisões $n\sqrt{2}\pi d^2\bar c\,\Delta t$, obtém-se o livre caminho médio $\lambda = 1/(n\sqrt{2}\pi d^2) = k_B T/(\sqrt{2}\pi d^2 p)$. Dividir $\lambda$ por uma dimensão do corpo $L$ produz o número de Knudsen, e reorganizar para $p$ fornece a pressão de ruptura.

## Exemplo resolvido

Um microcanal transporta nitrogênio a $T = 300\text{ K}$ e $p = 100\text{ kPa}$, com diâmetro molecular $d = 0{,}30\text{ nm}$, através de uma seção de largura $L = 10\,\mu\text{m}$. Calcule $\lambda$, $Kn$ e a pressão na qual $Kn$ atinge 0,01.
1. Livre caminho médio: $\lambda = k_B T/(\sqrt{2}\pi d^2 p) = 103{,}59\text{ nm}$.
2. Número de Knudsen: $Kn = \lambda/L = (103{,}59\times 10^{-9})/(10\times 10^{-6}) = 0{,}0104$.
3. Pressão de ruptura em $Kn = 0{,}01$: $p = k_B T/(\sqrt{2}\pi d^2 Kn L) = 1035{,}9\text{ Pa}$.
O resultado está bem acima do regime de transição à pressão atmosférica para um canal de $10\,\mu\text{m}$, de modo que o escoamento contínuo com deslizamento entra na discussão próximo dessa pressão.

## Contraexemplo

Considere um satélite em órbita a $150\text{ km}$ de altitude, onde a pressão é cerca de $10^{-4}\text{ Pa}$. Para um painel de $1\text{ m}$ e diâmetro molecular $0{,}30\text{ nm}$ a $300\text{ K}$, o livre caminho médio é da ordem de $40\text{ m}$, de modo que $Kn \sim 40$. Aplicar condições de contorno de Navier-Stokes sem deslizamento ali seria um contraexemplo ao uso do contínuo: as moléculas do gás atingem o painel individualmente e o escoamento é livre molecular, não uma camada limite viscosa suave.

## Erro comum

Um erro comum é comparar o livre caminho médio com o tamanho molecular $d$ em vez de com a escala macroscópica de escoamento $L$, ou deixar $\lambda$ em nanômetros e $L$ em micrômetros sem converter. Ambos os erros deslocam $Kn$ por potências de dez e classificam mal o regime. Sempre forme $\lambda/L$ em uma única unidade de comprimento consistente.

## Conceitos relacionados

Esta aula baseia-se em Seção de choque de colisão, livre caminho médio e transporte e em Análise dimensional e escalonamento físico. Ela fornece a base para as descrições lagrangiana e euleriana do escoamento e para os parâmetros de semelhança número de Reynolds e número de Mach.
