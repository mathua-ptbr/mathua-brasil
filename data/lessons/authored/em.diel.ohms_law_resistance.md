# Lei de Ohm, resistividade e efeito Joule

Em metais e em muitos semicondutores dopados a temperatura fixa, os portadores de carga aceleram brevemente sob a ação de um campo elétrico aplicado antes de sofrer espalhamento por vibrações da rede e impurezas, atingindo uma velocidade de deriva média estacionária proporcional a $\mathbf{E}$. Essa resposta linear do material é a lei de Ohm. Diferentemente da lei de Gauss ou da conservação da carga, a lei de Ohm é uma relação constitutiva empírica, e não uma lei fundamental da natureza: ela descreve com precisão resistores metálicos e eletrólitos em amplas faixas de operação, mas deixa de valer em diodos, plasmas e supercondutores. Sempre que uma corrente flui através de matéria resistiva, o trabalho do campo elétrico se converte irreversivelmente em energia térmica por meio do efeito Joule.

## Resistência de um fio a partir da resistividade e da geometria

Para um condutor cilíndrico uniforme de comprimento $L$, área de seção transversal $A$ e resistividade intrínseca $\rho_e$ (o inverso da condutividade elétrica $\sigma = 1/\rho_e$), a resistência macroscópica é
$$R = \rho_e \frac{L}{A} = \frac{L}{\sigma A}.$$
Fios mais longos se opõem mais fortemente à corrente ($R \propto L$), enquanto fios mais grossos oferecem canais de condução paralelos mais largos ($R \propto 1/A$).

## Lei de Ohm microscópica e macroscópica

Localmente, no interior de um condutor ôhmico isotrópico, a densidade de corrente é proporcional ao campo elétrico:
$$\mathbf{J} = \sigma \mathbf{E} = \frac{\mathbf{E}}{\rho_e}.$$
Para um fio uniforme de comprimento $L$ e área $A$ percorrido por uma corrente estacionária $I = J A$ sob uma queda de tensão $V = E L$, essa relação local se integra diretamente na lei de Ohm macroscópica:
$$V = I R.$$

## Potência do efeito Joule e energia dissipada

À medida que a carga $dq = I\,dt$ cai através da diferença de potencial $V$ em um resistor, o campo elétrico realiza trabalho $dW = V\,dq = V I\,dt$, que as colisões convertem em calor. A potência instantânea do efeito Joule é
$$P = I V = I^2 R = \frac{V^2}{R},$$
e, localmente, a potência dissipada por unidade de volume é $p = \mathbf{J}\cdot\mathbf{E} = \sigma E^2 = \rho_e J^2$. Ao longo de um intervalo de tempo estacionário $t$, a energia térmica total dissipada é $W = P t$.

## Definição

A resistência elétrica $R = V/I$ tem unidade SI ohm ($\Omega = \text{V/A} = \text{kg}\cdot\text{m}^2/(\text{s}^3\cdot\text{A}^2)$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-2}$). A resistividade $\rho_e$ tem unidade $\Omega\cdot\text{m}$, a condutividade $\sigma = 1/\rho_e$ tem unidade $\text{S/m} = (\Omega\cdot\text{m})^{-1}$ e a potência $P$ tem unidade watt ($\text{W} = \text{J/s}$). Convenção de sinais: a corrente convencional $I > 0$ flui através de um resistor passivo do potencial mais alto para o mais baixo, tornando a potência dissipada $P = I^2 R$ estritamente não negativa.

## Dedução

No modelo clássico de Drude, um elétron de carga $-e$ e massa $m$ entre colisões aleatórias (tempo médio de espalhamento $\tau_c$) acelera a $\mathbf{a} = -e\mathbf{E}/m$, adquirindo velocidade de deriva média $\mathbf{v}_d = -(e\tau_c/m)\mathbf{E}$. Substituindo em $\mathbf{J} = n(-e)\mathbf{v}_d$, obtém-se
$$\mathbf{J} = \left(\frac{n e^2 \tau_c}{m}\right)\mathbf{E} = \sigma \mathbf{E}.$$
Para um fio uniforme ao longo de $+x$, de comprimento $L$ e área $A$, com $E_x = V/L$ e $J_x = I/A$ constantes, reescrever $E_x = \rho_e J_x$ fornece $V/L = \rho_e (I/A)$, logo $V = (\rho_e L/A)I = I R$. Integrando a densidade de potência local $\mathbf{J}\cdot\mathbf{E}$ sobre o volume $AL$, obtém-se $P = (I/A)(V/L)(AL) = IV = I^2 R$.

## Exemplo resolvido

Um fio de aquecimento de nicromo com resistividade $\rho_e = 1,2 \times 10^{-6}\,\Omega\cdot\text{m}$, comprimento $L = 5,0\text{ m}$ e área de seção transversal $A = 0,50\text{ mm}^2 = 5,0 \times 10^{-7}\text{ m}^2$ é ligado a uma tensão $V = 24\text{ V}$. Determine sua resistência $R$, a corrente $I$ e a potência do efeito Joule $P$.

1. Resistência do fio:
$$R = \rho_e \frac{L}{A} = (1,2 \times 10^{-6}\,\Omega\cdot\text{m})\frac{5,0\text{ m}}{5,0 \times 10^{-7}\text{ m}^2} = 12\,\Omega.$$
2. Corrente pela lei de Ohm: $I = V/R = 24\text{ V} / 12\,\Omega = 2,0\text{ A}$.
3. Potência Joule dissipada: $P = I^2 R = (2,0\text{ A})^2 (12\,\Omega) = 48\text{ W}$ (equivalentemente $V^2/R = 576/12 = 48\text{ W}$).
Verificação de unidades: $(\Omega\cdot\text{m})\cdot\text{m}/\text{m}^2 = \Omega$ e $\text{A}^2\cdot\Omega = \text{A}\cdot\text{V} = \text{W}$.

## Casos limites e validade

- **Dependência com a temperatura:** O aquecimento aumenta o espalhamento pela rede em metais, elevando $\rho_e(T) \approx \rho_0[1 + \alpha(T - T_0)]$, de modo que um filamento incandescente se afasta do comportamento ôhmico de $R$ constante entre os estados frio e quente.
- **Dispositivos não ôhmicos e supercondutores:** Junções p-n de semicondutores exibem curvas $I(V)$ exponenciais, e supercondutores abaixo de $T_c$ caem para $\rho_e = 0$ de forma idêntica, permitindo correntes persistentes com perda Joule nula.

### Erro comum

Confundir a resistividade $\rho_e$ (uma propriedade intensiva do material, em $\Omega\cdot\text{m}$) com a resistência $R$ (uma propriedade extensiva do objeto, em $\Omega$), ou usar $P = V^2/R$ com a tensão total da bateria em vez da queda de tensão sobre aquele resistor específico em um circuito com vários resistores.

## Conceitos relacionados

Esta aula se apoia em Densidade de corrente elétrica e continuidade da carga e em Potência mecânica e taxa de transferência de energia. Ela fornece a base para as leis dos nós e das malhas de Kirchhoff e para Ondas eletromagnéticas em condutores e profundidade pelicular.
