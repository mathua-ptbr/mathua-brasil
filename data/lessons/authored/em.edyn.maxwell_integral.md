# Equações de Maxwell na forma integral e em meios materiais

Quando campos eletromagnéticos interagem com dielétricos, núcleos magnéticos e interfaces metálicas, acompanhar explicitamente cada carga ligada microscópica e cada laço de corrente atômica é impraticável. Expressar as equações de Maxwell em termos dos campos macroscópicos $\mathbf{E}, \mathbf{B}, \mathbf{D}, \mathbf{H}$ separa as fontes livres controladas externamente ($\rho_f, \mathbf{J}_f$) das respostas do material ($\mathbf{P}, \mathbf{M}$). Converter essas equações para a forma integral por meio dos teoremas da divergência e de Stokes permanece válido mesmo através de descontinuidades abruptas de material, onde as derivadas espaciais divergem, dando aos engenheiros controle direto sobre fluxo, circulação e condições de salto na interface em dispositivos reais.

## Fluxo de Gauss macroscópico para carga livre e fechamento do fluxo magnético

Sobre qualquer superfície fechada orientada $S$ que encerra carga livre $Q_{f,\text{enc}}$, as duas leis de fluxo macroscópicas são
$$\oint_S \mathbf{D} \cdot d\mathbf{A} = Q_{f,\text{enc}}, \qquad \oint_S \mathbf{B} \cdot d\mathbf{A} = 0.$$
Observe que $\mathbf{D}$ responde exclusivamente à carga livre, enquanto $\mathbf{B}$ (não $\mathbf{H}$!) sempre tem fluxo líquido nulo através de qualquer superfície fechada.

## Circulação de Faraday em torno de um laço que encerra fluxo variável no tempo

Em torno de qualquer contorno fechado estacionário $C$ que delimita uma superfície aberta $S$, a lei integral de Faraday assume exatamente a mesma forma na matéria e no vácuo:
$$\oint_C \mathbf{E} \cdot d\mathbf{l} = -\frac{d}{dt}\int_S \mathbf{B} \cdot d\mathbf{A} = -\frac{d\Phi_B}{dt}.$$
Como as correntes de polarização ligada e de magnetização não adicionam monopolos magnéticos, $\mathbf{E}$ e $\mathbf{B}$ entram diretamente na lei de Faraday sem constantes de material.

## Circulação macroscópica de Ampère-Maxwell em um meio dielétrico

Em torno de um laço fechado estacionário $C = \partial S$, a circulação do campo auxiliar $\mathbf{H}$ é igual à corrente de condução livre encerrada mais a taxa de variação do fluxo de deslocamento elétrico:
$$\oint_C \mathbf{H} \cdot d\mathbf{l} = I_{f,\text{enc}} + \frac{d}{dt}\int_S \mathbf{D} \cdot d\mathbf{A} = I_{f,\text{enc}} + \frac{d\Phi_D}{dt}.$$
Em um meio linear isotrópico ($\mathbf{D} = \varepsilon\mathbf{E}$, $\mathbf{B} = \mu\mathbf{H}$), a taxa de fluxo de deslocamento $d\Phi_D/dt = \kappa\varepsilon_0\,d\Phi_E/dt$ é ampliada pela constante dielétrica $\kappa$, reduzindo a velocidade das ondas eletromagnéticas para $v = 1/\sqrt{\mu\varepsilon} = c/\sqrt{\mu_r\kappa}$.

## Definição

As quatro equações de Maxwell macroscópicas na matéria combinam as definições universais de campo $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$ ($\text{C/m}^2$) e $\mathbf{H} = \mathbf{B}/\mu_0 - \mathbf{M}$ ($\text{A/m}$) com as fontes livres $\rho_f$ ($\text{C/m}^3$) e $\mathbf{J}_f$ ($\text{A/m}^2$). A corrente ligada total em meios variáveis no tempo inclui tanto a corrente de magnetização $\mathbf{J}_b = \nabla\times\mathbf{M}$ quanto a **corrente de polarização** $\mathbf{J}_p = \partial\mathbf{P}/\partial t$. As relações constitutivas para meios lineares isotrópicos homogêneos são $\mathbf{D} = \varepsilon\mathbf{E}$, $\mathbf{B} = \mu\mathbf{H}$ e $\mathbf{J}_f = \sigma\mathbf{E}$.

## Dedução

Na matéria variável no tempo, a densidade total de carga é $\rho = \rho_f + \rho_b = \rho_f - \nabla\cdot\mathbf{P}$; a densidade total de corrente inclui a corrente livre, a corrente de magnetização e a corrente de polarização proveniente dos dipolos moleculares oscilantes: $\mathbf{J} = \mathbf{J}_f + \nabla\times\mathbf{M} + \partial\mathbf{P}/\partial t$. (Verificando a continuidade: $\nabla\cdot\mathbf{J}_p = \partial(\nabla\cdot\mathbf{P})/\partial t = -\partial\rho_b/\partial t$, confirmando a conservação da carga ligada!) Substituindo na equação microscópica de Ampère-Maxwell $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$:
$$\nabla\times\left(\frac{\mathbf{B}}{\mu_0} - \mathbf{M}\right) = \mathbf{J}_f + \frac{\partial}{\partial t}(\varepsilon_0\mathbf{E} + \mathbf{P}) \implies \nabla\times\mathbf{H} = \mathbf{J}_f + \frac{\partial\mathbf{D}}{\partial t}.$$
Integrando sobre uma superfície aberta arbitrária $S$ delimitada por $C$ por meio do teorema de Stokes, obtém-se $\oint_C \mathbf{H}\cdot d\mathbf{l} = I_{f,\text{enc}} + d\Phi_D/dt$.

## Exemplo resolvido

Um laço amperiano circular de raio $r = 0,050\text{ m}$ está dentro de um dielétrico uniforme ($\kappa = 4,0$, $\mu_r = 1,0$) percorrido por uma densidade de corrente livre uniforme $J_f = 200\text{ A/m}^2$ ao longo de $+\hat{\mathbf{z}}$ e por um campo elétrico paralelo que cresce a $dE/dt = 5,0 \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Determine a corrente livre total encerrada $I_{f,\text{enc}}$, a corrente de deslocamento $I_d = d\Phi_D/dt$ e o campo auxiliar azimutal $H$ sobre o laço.

1. Área do laço: $A = \pi r^2 = \pi(0,050)^2 = 0,0025\pi \approx 7,854 \times 10^{-3}\text{ m}^2$.
2. Corrente livre encerrada: $I_{f,\text{enc}} = J_f A = (200)(7,854 \times 10^{-3}) = 1,571\text{ A}$.
3. Taxa de corrente de deslocamento ($\varepsilon = \kappa\varepsilon_0 = 4,0 \times 8,854 \times 10^{-12} = 3,5416 \times 10^{-11}\text{ F/m}$):
$$\frac{d\Phi_D}{dt} = \varepsilon A \frac{dE}{dt} = (3,5416 \times 10^{-11})(7,854 \times 10^{-3})(5,0 \times 10^{12}) = 1,391\text{ A}.$$
4. Circulação total $\oint \mathbf{H}\cdot d\mathbf{l} = 1,571 + 1,391 = 2,962\text{ A}$, resultando em
$$H = \frac{2,962\text{ A}}{2\pi(0,050\text{ m})} = \frac{2,962}{0,31416} \approx 9,43\text{ A/m}.$$
Verificação de unidades: $(\text{F/m})\cdot\text{m}^2\cdot(\text{V/(m}\cdot\text{s)}) = \text{C/s} = \text{A}$, e $\text{A/m}$ para $H$.

## Casos limites e validade

- **Meios dispersivos e não lineares:** As equações constitutivas $\mathbf{D} = \varepsilon\mathbf{E}$ e $\mathbf{B} = \mu\mathbf{H}$ pressupõem resposta linear instantânea; em frequências ópticas $\varepsilon(\omega)$ depende da frequência (dispersão), e em ferromagnetos ou ferroelétricos a histerese quebra a proporcionalidade simples, embora as próprias equações de Maxwell na forma integral permaneçam estritamente exatas.
- **Condições de contorno dinâmicas:** Aplicando as quatro equações integrais a caixas e laços que tendem a zero através de qualquer interface móvel ou estática, obtêm-se condições de salto universais: $D_{2\perp} - D_{1\perp} = \sigma_f$, $B_{2\perp} = B_{1\perp}$, $\mathbf{E}_{2\parallel} = \mathbf{E}_{1\parallel}$ e $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$.

### Erro comum

Esquecer a corrente de polarização $\mathbf{J}_p = \partial\mathbf{P}/\partial t$ ao calcular a corrente de deslocamento dentro de um dielétrico (usar $\varepsilon_0\,d\Phi_E/dt$ em vez de $\kappa\varepsilon_0\,d\Phi_E/dt$). Outra armadilha é supor $\oint \mathbf{H}\cdot d\mathbf{A} = 0$ em vez de $\oint \mathbf{B}\cdot d\mathbf{A} = 0$.

## Conceitos relacionados

Esta aula se baseia nas equações de Maxwell na forma diferencial, no deslocamento elétrico D e dielétricos lineares e no campo magnético auxiliar H e meios lineares. Ela constitui a base para a propagação de ondas e a análise de contornos ópticos em materiais reais.
