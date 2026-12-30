# Densidade de corrente elétrica e continuidade da carga

A carga elétrica é estritamente conservada em todo processo físico conhecido: a carga nunca pode ser criada ou destruída localmente, apenas transportada de uma região para outra. Para expressar essa lei de conservação local matematicamente, descrevemos o fluxo de carga com o vetor densidade de corrente $\mathbf{J}(\mathbf{r}, t)$, que acompanha tanto a direção do movimento das cargas quanto a corrente que atravessa uma área perpendicular unitária. Integrar $\mathbf{J}$ sobre uma superfície aberta fornece a corrente macroscópica $I$, enquanto tomar seu divergente relaciona o escoamento em um ponto diretamente à taxa com que a densidade de carga local $\rho$ diminui. Essa equação da continuidade sustenta as regras de nós em circuitos e forçou Maxwell a adicionar a corrente de deslocamento à lei de Ampère.

## Densidade de corrente, velocidade de deriva e corrente total

Quando portadores móveis de densidade numérica $n$ (portadores por unidade de volume) e carga $q$ se movem com velocidade de deriva média $\mathbf{v}_d$, a densidade de corrente é
$$\mathbf{J} = n q \mathbf{v}_d.$$
Para uma densidade de corrente uniforme $\mathbf{J}$ atravessando uma área de seção transversal plana $A$ com vetor unitário normal $\hat{\mathbf{n}}$, a corrente elétrica total é
$$I = \int_S \mathbf{J}\cdot d\mathbf{A} = J A \cos\theta.$$
Por convenção, $\mathbf{J}$ aponta na direção em que cargas positivas se movem (oposta à velocidade de deriva dos elétrons quando $q = -e < 0$).

## Conservação local da carga pela equação da continuidade

A conservação local da carga elétrica é expressa na forma diferencial pela equação da continuidade:
$$\nabla \cdot \mathbf{J} + \frac{\partial \rho}{\partial t} = 0 \implies \frac{\partial \rho}{\partial t} = -\nabla \cdot \mathbf{J}.$$
Se mais corrente sai de um volume infinitesimal do que entra ($\nabla\cdot\mathbf{J} > 0$), a densidade de carga nesse ponto deve diminuir ($\partial\rho/\partial t < 0$). Correntes estacionárias satisfazem $\partial\rho/\partial t = 0$, o que exige $\nabla\cdot\mathbf{J} = 0$ em todos os pontos.

## Corrente líquida para fora e taxa de decaimento da carga encerrada

Integrar a equação da continuidade sobre um volume fechado fixo $\mathcal{V}$ limitado pela superfície fechada $S = \partial\mathcal{V}$ com normal externa $\hat{\mathbf{n}}$ fornece a lei de conservação integral:
$$I_{\text{out}} = \oint_S \mathbf{J}\cdot d\mathbf{A} = -\frac{dQ_{\text{enc}}}{dt}.$$
Em um condutor ôhmico de condutividade $\sigma$ e permissividade $\varepsilon$, combinar $\mathbf{J} = \sigma\mathbf{E}$ e $\nabla\cdot\mathbf{E} = \rho/\varepsilon$ resulta em $\partial\rho/\partial t = -(\sigma/\varepsilon)\rho$, de modo que qualquer carga interna decai exponencialmente com tempo de relaxação $\tau = \varepsilon/\sigma$.

## Definição

A corrente elétrica $I = dQ/dt$ tem unidade base do SI ampere ($\text{A} = \text{C/s}$, dimensão $\text{I}$). A densidade de corrente volumétrica $\mathbf{J}$ tem unidade do SI $\text{A/m}^2$ (dimensão $\text{I}\cdot\text{L}^{-2}$), a densidade de portadores $n$ tem unidade $\text{m}^{-3}$ e a velocidade de deriva $v_d$ tem unidade $\text{m/s}$. Para uma superfície fechada $S$, a convenção de normal externa significa que $I_{\text{out}} > 0$ representa carga positiva líquida saindo do volume encerrado, acompanhada de $dQ_{\text{enc}}/dt < 0$.

## Dedução

Considere um volume de controle fixo $\mathcal{V}$ encerrado pela superfície $S = \partial\mathcal{V}$. A carga total no interior é $Q_{\text{enc}}(t) = \int_{\mathcal{V}} \rho(\mathbf{r}, t)\,d\tau$. Como a carga não pode desaparecer nem surgir espontaneamente, a taxa com que $Q_{\text{enc}}$ diminui deve ser igual à taxa líquida com que a carga atravessa $S$ para fora:
$$-\frac{d}{dt}\int_{\mathcal{V}} \rho(\mathbf{r}, t)\,d\tau = \oint_S \mathbf{J}(\mathbf{r}, t)\cdot d\mathbf{A}.$$
Traga a derivada temporal para dentro da integral sobre o volume fixo e aplique o teorema da divergência ao lado direito:
$$\int_{\mathcal{V}} \left(\frac{\partial \rho}{\partial t} + \nabla \cdot \mathbf{J}\right) d\tau = 0.$$
Como isso vale para todo subvolume arbitrário $\mathcal{V}$, o próprio integrando deve se anular identicamente: $\partial\rho/\partial t + \nabla\cdot\mathbf{J} = 0$.

## Exemplo resolvido

Dentro de um canal de plasma coaxial, a densidade de corrente é $\mathbf{J}(x, y, z) = (3x^2\hat{\mathbf{x}} + 4y\hat{\mathbf{y}} - 2z\hat{\mathbf{z}})\text{ A/m}^2$ (com $x, y, z$ em metros). Encontre $\partial\rho/\partial t$ em $(x, y, z) = (2\text{ m}, 1\text{ m}, 3\text{ m})$.

1. Calcule o divergente cartesiano de $\mathbf{J}$:
$$\nabla \cdot \mathbf{J} = \frac{\partial (3x^2)}{\partial x} + \frac{\partial (4y)}{\partial y} + \frac{\partial (-2z)}{\partial z} = 6x + 4 - 2 = 6x + 2.$$
2. Calcule em $x = 2\text{ m}$: $\nabla\cdot\mathbf{J} = 6(2) + 2 = 14\text{ A/m}^3$.
3. Aplique a equação da continuidade:
$$\frac{\partial \rho}{\partial t} = -\nabla \cdot \mathbf{J} = -14\text{ C/(m}^3\cdot\text{s)}.$$
Verificação de unidades: $(\text{A/m}^2)/\text{m} = \text{A/m}^3 = \text{C/(m}^3\cdot\text{s)}$, compatível com $\partial\rho/\partial t$.

## Casos limites e validade

- **Limite magnetostático estacionário ($\partial\rho/\partial t = 0$):** $\nabla\cdot\mathbf{J} = 0$ força os tubos de corrente a formar laços fechados ou seguir ao infinito, o que fornece diretamente a regra dos nós de Kirchhoff $\sum I_{\text{in}} = \sum I_{\text{out}}$ em circuitos concentrados.
- **Limite de carregamento em alta frequência:** Próximo a placas de capacitores ou antenas, onde a carga se acumula rapidamente ($\partial\rho/\partial t \neq 0$), a condição de corrente estacionária $\nabla\cdot\mathbf{J} = 0$ falha e a equação da continuidade completa é essencial.

### Erro comum

Tratar a corrente $I$ como vetor em vez de escalar de fluxo, ou omitir o sinal de menos em $\partial\rho/\partial t = -\nabla\cdot\mathbf{J}$, o que afirma erroneamente que um divergente positivo para fora aumenta a densidade de carga encerrada.

## Conceitos relacionados

Esta aula se apoia na lei de Gauss para o fluxo elétrico e no divergente. Ela fornece a base para a lei de Ohm, resistividade e efeito Joule, a lei de Biot-Savart para correntes estacionárias, a corrente de deslocamento de Maxwell e a corrente de probabilidade e conservação local.
