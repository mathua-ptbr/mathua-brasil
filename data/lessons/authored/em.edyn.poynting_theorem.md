# Vetor de Poynting e balanço de energia eletromagnética

Como a energia elétrica viaja de uma usina até uma lâmpada, ou do Sol até a Terra através do espaço vazio? Não dentro dos próprios elétrons do cobre — que se deslocam a milímetros por segundo — mas através dos campos elétrico e magnético ao redor! O teorema de Poynting expressa a conservação local da energia eletromagnética: a taxa com que a energia de campo armazenada dentro de um volume diminui é igual ao trabalho de Joule realizado sobre as cargas no interior mais o fluxo líquido de energia eletromagnética que escapa pela superfície de fronteira. Esse fluxo direcional de energia é dado pelo vetor de Poynting $\mathbf{S} = (\mathbf{E}\times\mathbf{B})/\mu_0$, que aponta perpendicularmente tanto a $\mathbf{E}$ quanto a $\mathbf{B}$, ao longo do fluxo de energia.

## Módulo do fluxo instantâneo de energia de Poynting

Em qualquer ponto no vácuo (ou em um meio linear não magnético), a potência eletromagnética instantânea que atravessa uma unidade de área perpendicular ao fluxo de energia é dada pelo vetor de Poynting
$$\mathbf{S} = \frac{1}{\mu_0}(\mathbf{E} \times \mathbf{B}) = \mathbf{E} \times \mathbf{H}.$$
Quando $\mathbf{E}$ e $\mathbf{B}$ são perpendiculares (como em ondas planas ou no exterior de um fio retilíneo de corrente contínua), seu módulo se simplifica para $S = E B / \mu_0 = E H$, com direção dada pela regra da mão direita de $\mathbf{E}$ para $\mathbf{B}$.

## Intensidade média no tempo e amplitude RMS do campo

Para uma onda eletromagnética plana senoidal no vácuo com amplitude do campo elétrico $E_0$ e amplitude magnética $B_0 = E_0/c$, o fluxo de energia médio no tempo (irradiância ou intensidade $I = \langle S \rangle$) faz a média de $\cos^2(kz - \omega t)$ resultar em $\frac{1}{2}$:
$$I = \langle S \rangle = \frac{E_0 B_0}{2\mu_0} = \frac{E_0^2}{2\mu_0 c} = \frac{E_{\text{rms}}^2}{Z_0},$$
onde $Z_0 = \mu_0 c = \sqrt{\mu_0/\varepsilon_0} \approx 376,73\,\Omega$ é a **impedância do vácuo** e $E_{\text{rms}} = E_0/\sqrt{2}$.

## Influxo de energia de Poynting em um resistor cilíndrico com aquecimento Joule

Considere um fio cilíndrico uniforme de raio $a$, comprimento $L$ e resistência $R$ percorrido por uma corrente estacionária $I$ sob tensão $V = I R$. Em sua superfície cilíndrica, o campo elétrico axial é $E = V/L$ e o campo magnético azimutal é $B = \mu_0 I/(2\pi a)$. O vetor de Poynting $\mathbf{S} = (\mathbf{E}\times\mathbf{B})/\mu_0$ aponta radialmente *para dentro* do fio, com módulo $S = E B/\mu_0 = V I/(2\pi a L)$. Multiplicando pela área lateral do fio $2\pi a L$, obtém-se a potência total que flui dos campos ao redor:
$$P_{\text{in}} = S (2\pi a L) = V I = I^2 R,$$
que coincide exatamente com a taxa de aquecimento Joule!

## Definição

O vetor de Poynting $\mathbf{S} = \frac{1}{\mu_0}\mathbf{E}\times\mathbf{B}$ tem unidade SI watt por metro quadrado ($\text{W/m}^2 = \text{J/(s}\cdot\text{m}^2)$, dimensão $\text{M}\cdot\text{T}^{-3}$). A densidade total de energia eletromagnética no vácuo é $u = u_E + u_B = \frac{1}{2}(\varepsilon_0 E^2 + B^2/\mu_0)$ ($\text{J/m}^3$). O teorema de Poynting nas formas diferencial e integral é
$$\frac{\partial u}{\partial t} + \nabla\cdot\mathbf{S} = -\mathbf{J}\cdot\mathbf{E}, \qquad -\frac{d}{dt}\int_{\mathcal{V}} u\,d\tau = \int_{\mathcal{V}} \mathbf{J}\cdot\mathbf{E}\,d\tau + \oint_{\partial\mathcal{V}} \mathbf{S}\cdot d\mathbf{A}.$$
Aqui $d\mathbf{A}$ aponta para fora, de modo que $\oint \mathbf{S}\cdot d\mathbf{A} > 0$ representa a potência líquida que sai do volume $\mathcal{V}$.

## Dedução

Comece pela taxa de trabalho eletromagnético por unidade de volume realizado sobre as cargas ($\mathbf{J}\cdot\mathbf{E}$); elimine $\mathbf{J}$ usando a lei de Ampère-Maxwell $\mathbf{J} = \frac{1}{\mu_0}(\nabla\times\mathbf{B}) - \varepsilon_0\,\partial\mathbf{E}/\partial t$:
$$\mathbf{J}\cdot\mathbf{E} = \frac{1}{\mu_0}\mathbf{E}\cdot(\nabla\times\mathbf{B}) - \varepsilon_0 \mathbf{E}\cdot\frac{\partial\mathbf{E}}{\partial t}.$$
Aplique a identidade vetorial $\nabla\cdot(\mathbf{E}\times\mathbf{B}) = \mathbf{B}\cdot(\nabla\times\mathbf{E}) - \mathbf{E}\cdot(\nabla\times\mathbf{B})$ e substitua a lei de Faraday $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$:
$$\mathbf{J}\cdot\mathbf{E} = -\frac{1}{\mu_0}\nabla\cdot(\mathbf{E}\times\mathbf{B}) - \frac{1}{\mu_0}\mathbf{B}\cdot\frac{\partial\mathbf{B}}{\partial t} - \varepsilon_0\mathbf{E}\cdot\frac{\partial\mathbf{E}}{\partial t} = -\nabla\cdot\mathbf{S} - \frac{\partial}{\partial t}\left(\frac{1}{2}\varepsilon_0 E^2 + \frac{1}{2\mu_0}B^2\right).$$
Reorganizando, obtém-se $\partial u/\partial t + \nabla\cdot\mathbf{S} = -\mathbf{J}\cdot\mathbf{E}$, e a integração sobre o volume $\mathcal{V}$ pelo teorema da divergência completa a demonstração.

## Exemplo resolvido

Um feixe de laser no vácuo tem amplitude de pico do campo elétrico $E_0 = 600\text{ V/m}$ e área de seção transversal $A = 2,0\text{ mm}^2 = 2,0 \times 10^{-6}\text{ m}^2$. Usando $Z_0 = \mu_0 c = 377\,\Omega$ (ou $c = 3,0 \times 10^8\text{ m/s}$, $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$), calcule o campo magnético de pico $B_0$, a intensidade média $I$ e a potência total do laser $P$.

1. Campo magnético de pico: $B_0 = E_0 / c = 600 / (3,0 \times 10^8) = 2,0 \times 10^{-6}\text{ T} = 2,0\,\mu\text{T}$.
2. Intensidade média no tempo:
$$I = \frac{E_0^2}{2 Z_0} = \frac{600^2}{2(376,73)} = \frac{360000}{753,46} \approx 477,8\text{ W/m}^2.$$
3. Potência total do feixe: $P = I A = (477,8\text{ W/m}^2)(2,0 \times 10^{-6}\text{ m}^2) = 9,56 \times 10^{-4}\text{ W} = 0,956\text{ mW}$.
Verificação de unidades: $(\text{V/m})^2 / (\text{V/A}) = \text{V}\cdot\text{A/m}^2 = \text{W/m}^2$, e $(\text{W/m}^2)\cdot\text{m}^2 = \text{W}$.

## Casos limites e validade

- **Campos cruzados estáticos ($\partial u/\partial t = 0, \mathbf{J} = \mathbf{0}$):** Um ímã estacionário ao lado de uma esfera carregada produz $\mathbf{S} = (\mathbf{E}\times\mathbf{B})/\mu_0$ não nulo circulando em laços fechados ($\nabla\cdot\mathbf{S} = 0$), entregando potência líquida nula a qualquer volume fechado.
- **Meios dispersivos e com perdas:** Em materiais com $\varepsilon(\omega)$ dependente da frequência, $\frac{1}{2}\varepsilon E^2$ deve ser modificado para incluir a energia de dispersão do material, enquanto $\mathbf{S} = \mathbf{E}\times\mathbf{H}$ ainda descreve o fluxo instantâneo de energia na superfície.

### Erro comum

Esquecer o fator $\frac{1}{2}$ ao converter a amplitude de pico do campo $E_0$ para a intensidade média ($I = E_0^2/(2 Z_0)$ versus $E_{\text{rms}}^2/Z_0$), ou supor que a energia elétrica flui longitudinalmente *dentro* do fio de cobre em vez de entrar radialmente pela superfície do fio a partir do campo de Poynting exterior.

## Conceitos relacionados

Esta aula se baseia em Equações de Maxwell na forma diferencial, Energia potencial eletrostática e densidade de energia de campo e Autoindutância e energia do campo magnético. Ela fornece a base para Momento eletromagnético e tensor de tensões de Maxwell e Radiação de dipolo elétrico e fórmula de Larmor.
