# Energia de deformação elástica e reciprocidade de Betti

O trabalho realizado por cargas externas sobre um corpo elástico linear é armazenado de forma reversível como energia de deformação elástica. A densidade de energia de deformação é quadrática na tensão ou na deformação, portanto é sempre não negativa para um material estável. O teorema de Clapeyron e o teorema de Castigliano relacionam a energia armazenada a forças e deslocamentos generalizados. O teorema da reciprocidade de Betti mostra que o trabalho realizado por um sistema de cargas através dos deslocamentos de outro é igual ao trabalho realizado na ordem inversa quando o corpo é elástico linear.

## Densidade de energia de deformação em tensão uniaxial

Para um material elástico linear sob tensão uniaxial, a energia de deformação por unidade de volume é
$$u = \frac{1}{2}\sigma\varepsilon = \frac{\sigma^2}{2E} = \frac{1}{2}E\varepsilon^2.$$
Com $\sigma = 200\text{ MPa}$ e $E = 200\text{ GPa}$, $u = (200\times10^6)^2/[2(200\times10^9)] = 1,00\times10^5\text{ J/m}^3 = 100\text{ kJ/m}^3$. O fator um meio vem da média da tensão ao longo do caminho de carregamento linear de zero até o valor final. Como $\sigma^2 \ge 0$ e $E>0$, a energia armazenada é não negativa e se anula apenas quando a tensão é zero.

## Energia de deformação axial e o teorema de Castigliano

Para uma barra axial uniforme de comprimento $L$, área da seção transversal $A$ e módulo de Young $E$ sob força de tração $P$, a energia de deformação total é
$$U = \frac{P^2 L}{2EA}.$$
Com $P = 50\text{ kN}$, $L = 2,0\text{ m}$, $E = 200\text{ GPa}$ e $A = 10\text{ cm}^2 = 1,00\times10^{-3}\text{ m}^2$, $EA = 2,00\times10^8\text{ N}$ e $U = (50\times10^3)^2(2,0)/[2(2,00\times10^8)] = 12,5\text{ J}$. O segundo teorema de Castigliano afirma que o deslocamento na direção de uma carga é igual a $\partial U/\partial P$; derivando, obtém-se $\delta = PL/(EA)$, o alongamento axial usual.

## Reciprocidade de Maxwell-Betti e flexibilidade cruzada

A reciprocidade de Maxwell-Betti afirma que, para um corpo elástico linear, o trabalho do sistema de cargas 1 através dos deslocamentos causados pelo sistema 2 é igual ao trabalho do sistema 2 através dos deslocamentos causados pelo sistema 1. Para uma viga em balanço de comprimento $L$ carregada na extremidade livre por $P$, a deflexão a uma distância $a$ do apoio fixo é
$$\delta(a) = \frac{Pa^2(3L-a)}{6EI}.$$
Isso é igual à deflexão na extremidade livre produzida quando a mesma carga é aplicada em $a$, uma verificação direta da reciprocidade. Com $P = 100\text{ N}$, $L = 1,0\text{ m}$, $a = 0,5\text{ m}$, $E = 200\text{ GPa}$ e $I = 100\text{ cm}^4 = 1,00\times10^{-6}\text{ m}^4$, $\delta = 0,052\text{ mm}$. A reciprocidade permite que um coeficiente de flexibilidade forneça dois casos de carregamento sem resolver a viga duas vezes.

## Definições e equações governantes

Para um sólido elástico linear, a densidade de energia de deformação é $W = \frac{1}{2}\sigma_{ij}\varepsilon_{ij} = \frac{1}{2}\lambda(\varepsilon_{kk})^2 + \mu\varepsilon_{ij}\varepsilon_{ij}$. A positividade definida exige $\lambda + 2\mu/3 > 0$ e $\mu > 0$, de modo que $W \ge 0$ com igualdade apenas para deformação nula. Integrando sobre o corpo, obtém-se a energia armazenada total $U = \int_V W\,dV$. Se as cargas externas são aplicadas proporcionalmente de zero até os valores finais em uma estrutura linear, o trabalho realizado é igual a $\frac{1}{2}\sum P_i\delta_i = U$. O teorema de Castigliano decorre da diferenciação da energia complementar; para um corpo elástico linear, ele afirma que $\delta_i = \partial U/\partial P_i$. Para uma barra axial uniforme, $\sigma = P/A$ é constante e o volume é $AL$, logo $U = (\sigma^2/(2E))AL = P^2L/(2EA)$. O teorema de Betti decorre da simetria do operador de rigidez elástica: o trabalho mútuo $\int_V \sigma^{(1)}_{ij}\varepsilon^{(2)}_{ij}\,dV$ é igual a $\int_V \sigma^{(2)}_{ij}\varepsilon^{(1)}_{ij}\,dV$ pela igualdade das contrações mistas e pela simetria da lei de Hooke. Assim, uma matriz de flexibilidade $C_{ij}$ com $\delta_i = C_{ij}P_j$ é simétrica, $C_{12} = C_{21}$. Para uma viga em balanço, a deflexão em $a$ devida a uma carga $P$ na extremidade livre é $P a^2(3L-a)/(6EI)$; a deflexão na extremidade livre devida a uma carga $P$ aplicada em $a$ é a mesma, por reciprocidade.

## Dedução

Para uma barra uniforme, $U = \int_V (\sigma^2/(2E))dV$. Com força axial constante $P$, $\sigma = P/A$, logo $U = (P^2/(2EA^2))(AL) = P^2L/(2EA)$. Derivando em relação a $P$, obtém-se $\partial U/\partial P = PL/(EA) = \delta$, o que coincide com a integração direta da deformação $\varepsilon = P/(EA)$. Para uma viga em balanço carregada na extremidade livre, integrando a energia do momento fletor $U = \int_0^L M(x)^2/(2EI)\,dx$ com $M(x) = -P(L-x)$, obtém-se $U = P^2L^3/(6EI)$, e $\partial U/\partial P = PL^3/(3EI)$ reproduz a deflexão na extremidade livre. Para encontrar a deflexão interna em $a$ a partir de uma carga na extremidade livre, aplica-se uma carga fictícia $Q$ em $a$; o termo cruzado na energia entre $P$ e $Q$ é linear em $Q$ e sua derivada em $Q=0$ fornece $Pa^2(3L-a)/(6EI)$. A simetria desse coeficiente cruzado é exatamente a reciprocidade de Betti: a deflexão em $a$ devida a $P$ na extremidade livre é igual à deflexão na extremidade livre devida a $P$ em $a$.

## Exemplo resolvido

Uma barra de aço tem $P = 50\text{ kN}$, $L = 2\text{ m}$, $E = 200\text{ GPa}$ e $A = 10\text{ cm}^2$. Determine sua energia de deformação e seu alongamento. Determine também a densidade de energia de deformação uniaxial a $200\text{ MPa}$ e a deflexão interna de uma viga em balanço de comprimento $1\text{ m}$, $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$ em $a = 0,5\text{ m}$.
1. Energia axial: $U = P^2L/(2EA) = (50\times10^3)^2(2,0)/(2(200\times10^9)(1,0\times10^{-3})) = 12,5\text{ J}$.
2. Alongamento axial: $\delta = \partial U/\partial P = PL/(EA) = 50\times10^3(2,0)/(2,0\times10^8) = 0,500\text{ mm}$.
3. Densidade de energia: $u = \sigma^2/(2E) = (200\times10^6)^2/(2\times200\times10^9) = 100\text{ kJ/m}^3$.
4. Deflexão cruzada: $\delta = 100(0,5)^2(3(1,0)-0,5)/(6(200\times10^9)(1,0\times10^{-6})) = 0,052\text{ mm}$.

## Contraexemplo

Um estudante supõe que uma estrutura com relação não linear carga-deflexão $P = k\delta^n$ com $n \ne 1$ ainda obedece a $\partial U/\partial P = \delta$ com $U = \frac{1}{2}P\delta$. Para uma mola elástica não linear, a energia complementar e a energia de deformação são diferentes, e o fator um meio se aplica apenas à resposta linear. A reciprocidade de Betti também falha para um corpo não linear ou elastoplástico que descarrega ao longo de um caminho diferente: aplicar a carga 1 e depois a 2 deixa deformação residual, e a relação de trabalho mútuo deixa de valer porque o operador de rigidez depende do histórico de carregamento.

## Erro comum

Usar $U = P^2L/(EA)$ sem o fator um meio dobra a energia de deformação. Confundir força em quilonewtons com newtons e área em centímetros quadrados com metros quadrados causa erros de fatores de $10^6$ e $10^{-4}$. Na reciprocidade de Betti, aplicar dois sistemas de cargas simultaneamente e então afirmar que o trabalho total é igual à soma dos trabalhos individuais ignora o termo cruzado; o termo cruzado é exatamente o que a simetria da matriz de flexibilidade controla.

## Conceitos relacionados

Esta aula se baseia em Elasticidade linear isotrópica e lei de Hooke e em Trabalho e energia cinética. Ela fornece a base para métodos energéticos estruturais, matrizes de rigidez do método dos elementos finitos e taxas de liberação de energia de fratura.
