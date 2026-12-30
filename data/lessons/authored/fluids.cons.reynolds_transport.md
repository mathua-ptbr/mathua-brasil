# Teorema do transporte de Reynolds

Para um volume de controle em movimento ou em deformação, a taxa de variação de uma grandeza extensiva no interior do volume difere da derivada material da mesma grandeza porque o fluido atravessa a fronteira. O teorema do transporte de Reynolds relaciona a derivada material de uma integral de volume à derivada temporal sobre um volume de controle fixo mais uma integral de fluxo sobre sua superfície. É a ponte das leis de conservação lagrangianas para os balanços eulerianos em volumes de controle.

## Transporte de Reynolds de um escalar

Para uma grandeza extensiva com valor específico $\phi$, o teorema afirma
$$\frac{d}{dt}\int_{V(t)} \rho\phi\,dV = \frac{d}{dt}\int_{CV}\rho\phi\,dV + \oint_{CS}\rho\phi\,\mathbf{u}\cdot\mathbf{n}\,dA.$$
Para um volume de controle estacionário com entrada e saída uniformes, o termo de armazenamento se anula e o transporte líquido para fora é $\dot m_{\mathrm{out}}\phi_{\mathrm{out}} - \dot m_{\mathrm{in}}\phi_{\mathrm{in}}$. Com densidade da água $1000\text{ kg/m}^3$, $Q = 20\text{ L/s}$, $h_{\mathrm{in}} = 200\text{ kJ/kg}$ e $h_{\mathrm{out}} = 150\text{ kJ/kg}$, a taxa líquida de transporte de entalpia é $1000(0,02)(50) = 1000\text{ kW}$.

## Balanço de massa para um volume de controle

Fazendo $\phi = 1$ no teorema do transporte, obtém-se o balanço de massa
$$\frac{d}{dt}\int_{CV}\rho\,dV + \oint_{CS}\rho\,\mathbf{u}\cdot\mathbf{n}\,dA = 0.$$
Para um volume de controle rígido de volume constante preenchido com líquido incompressível de densidade $\rho$, isso se reduz a $dm/dt = \rho(Q_{\mathrm{in}} - Q_{\mathrm{out}})$. Com $\rho = 1000\text{ kg/m}^3$, $Q_{\mathrm{in}} = 30\text{ L/s}$ e $Q_{\mathrm{out}} = 25\text{ L/s}$, $dm/dt = 1000(0,030 - 0,025) = 5\text{ kg/s}$. Sinal positivo significa que a massa se acumula no interior do volume.

## Fluxo através de uma superfície inclinada

A integral de fluxo $\oint \mathbf{u}\cdot\mathbf{n}\,dA$ conta apenas a componente da velocidade normal a uma superfície. Para uma superfície plana de área $A$ com vetor unitário normal formando ângulo $\theta$ com uma velocidade uniforme de módulo $U$, o fluxo volumétrico é $Q = U A \cos\theta$. Com $U = 3\text{ m/s}$, $A = 2\text{ m}^2$ e $\theta = 60^\circ$, $Q = 3(2)(0,5) = 3,00\text{ m}^3/\text{s}$. Em $\theta = 90^\circ$ a velocidade é tangente à superfície e nenhum fluido a atravessa.

## Definições e equações governantes

Seja $V(t)$ um volume material que se move com velocidade $\mathbf{u}(\mathbf{x},t)$ e seja $CV$ um volume de controle fixo que coincide com $V$ no instante considerado. Para um campo de densidade $\rho$ e uma grandeza específica $\phi$, a taxa material de variação é $d/dt\int_{V(t)}\rho\phi\,dV = \int_{V(t)}\rho\,D\phi/Dt\,dV$. O teorema do transporte a expressa como $\partial_t\int_{CV}\rho\phi\,dV + \oint_{CS}\rho\phi\,\mathbf{u}\cdot\mathbf{n}\,dA$, em que $\mathbf{n}$ é o vetor unitário normal exterior. A conservação de massa tem $\phi = 1$ e fonte nula; a conservação do momento linear tem $\phi = \mathbf{u}$ com forças de superfície e de corpo como fontes; a conservação de energia tem $\phi = e + \frac{1}{2}|\mathbf{u}|^2 + gz$ com fluxo de calor e trabalho. O sinal do termo de superfície é positivo para fora, de modo que a entrada contribui com sinal negativo.

## Dedução

Comece pela regra de Leibniz para um domínio em movimento. A fronteira se move com velocidade normal $\mathbf{u}\cdot\mathbf{n}$, então a derivada temporal de $\int_{V(t)} f\,dV$ tem um termo de domínio $\int \partial_t f\,dV$ e um termo de fronteira $\oint f (\mathbf{u}\cdot\mathbf{n})\,dA$. Fazendo $f = \rho\phi$ obtém-se diretamente o teorema do transporte. Para um volume de controle fixo, o primeiro termo é uma derivada parcial ordinária em coordenadas fixas e a integral de fronteira é o fluxo líquido para fora. Aplicando o teorema da divergência, a integral de superfície se converte em $\int_{CV}\nabla\cdot(\rho\phi\mathbf{u})\,dV$; combinando com a derivada temporal local obtém-se o balanço diferencial. Para escoamento uniforme e superfície plana, $\mathbf{u}\cdot\mathbf{n} = U\cos\theta$ é constante, então a integral de superfície é simplesmente $UA\cos\theta$.

## Exemplo resolvido

Água de densidade $1000\text{ kg/m}^3$ entra em um volume de controle estacionário a $20\text{ L/s}$ com entalpia específica $200\text{ kJ/kg}$ e sai à mesma vazão com $150\text{ kJ/kg}$. Determine a taxa líquida de transporte e o fluxo através de uma superfície de $2\text{ m}^2$ a $60^\circ$ de uma corrente de $3\text{ m/s}$.
1. Vazão mássica: $\dot m = \rho Q = 1000 \times 0,020 = 20\text{ kg/s}$.
2. Transporte de entalpia: $\dot m(h_{in} - h_{out}) = 20 \times (200 - 150) = 1000\text{ kW}$.
3. Fluxo inclinado: $Q = UA\cos\theta = 3 \times 2 \times \cos 60^\circ = 3,00\text{ m}^3/\text{s}$.
4. Verificação de unidades: $\text{kg/m}^3 \times \text{m}^3/\text{s} \times \text{kJ/kg} = \text{kJ/s} = \text{kW}$.

## Contraexemplo

Um volume de controle tem vazões de entrada e saída iguais a $10\text{ L/s}$, então um estudante conclui que o transporte líquido de toda grandeza é nulo. Para um escalar passivo com concentrações iguais na entrada e na saída isso vale, mas se a temperatura de entrada é $80\,^\circ\text{C}$ e a de saída é $20\,^\circ\text{C}$, o transporte líquido de entalpia é $\rho Q c_p(60\,\text{K})$ e não é nulo. Vazão mássica igual não implica transporte igual de toda grandeza específica. Por outro lado, um tanque fechado com vazão nula ainda pode alterar sua massa ou energia interna por meio de trabalho de fronteira ou calor.

## Erro comum

Omitir o fator cosseno em um fluxo inclinado ou inverter o sinal da normal exterior são erros comuns. Outro erro é usar a derivada material dentro de um volume de controle fixo sem o fluxo de superfície; isso ignora o fluido que atravessa a fronteira. Em escoamento estacionário, confundir a vazão volumétrica $Q$ com a vazão mássica $\rho Q$ faz todo balanço de energia ou de momento perder o fator de densidade.

## Conceitos relacionados

Esta aula se apoia em Derivada material e aceleração convectiva e no Teorema da divergência. Ela fornece a base para a equação da continuidade, a equação do momento de Cauchy e os balanços em volumes de controle para massa, momento e energia.
