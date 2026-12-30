# Lei de Faraday da indução eletromagnética

Campos magnéticos estáticos nunca geram correntes elétricas por si sós, mas sempre que o fluxo magnético que atravessa um circuito condutor varia no tempo — seja porque o campo se intensifica, se enfraquece, gira, ou porque o circuito se move — uma força eletromotriz impulsiona corrente pelo circuito. A lei de Faraday revela algo ainda mais profundo do que a indução em circuitos: um campo magnético variável no tempo cria um campo elétrico rotacional e não conservativo em todo o espaço ao redor, mesmo no vácuo, sem nenhum fio presente. Esse acoplamento entre magnetismo variável no tempo e eletricidade variável no espaço alimenta geradores elétricos, transformadores, fogões por indução e a própria propagação da luz.

## Fluxo magnético através de uma espira orientada

Para uma espira plana de área $A$ com vetor unitário normal $\hat{\mathbf{n}}$ em um campo magnético uniforme $\mathbf{B}$, o fluxo magnético através de uma espira é
$$\Phi_B = \int_S \mathbf{B}\cdot d\mathbf{A} = B A \cos\theta,$$
em que $\theta$ é o ângulo entre $\mathbf{B}$ e $\hat{\mathbf{n}}$. Para uma bobina compactamente enrolada com $N$ espiras idênticas, o enlace de fluxo total é $\Lambda_B = N \Phi_B$.

## Força eletromotriz induzida por um campo magnético variável no tempo

A lei de Faraday afirma que a força eletromotriz induzida ao longo de um circuito fechado de $N$ espiras é igual à taxa de variação temporal negativa do enlace de fluxo magnético total:
$$\mathcal{E} = \oint_C \mathbf{E}\cdot d\mathbf{l} = -N \frac{d\Phi_B}{dt}.$$
Quando uma bobina plana de área $A$ está em ângulo fixo $\theta$ em um campo uniformemente variável $B(t)$, isso se reduz a $\mathcal{E} = -N A \cos\theta\,(dB/dt)$. O sinal negativo expressa a lei de Lenz: a corrente induzida se opõe à variação do fluxo.

## Campo elétrico não conservativo induzido em torno de um solenoide variável

No interior de um solenoide cilíndrico infinitamente longo de raio $R$ cujo campo magnético axial uniforme varia a uma taxa constante $dB/dt$, a simetria cilíndrica força o campo elétrico induzido $\mathbf{E}$ a formar círculos concêntricos em torno do eixo. Aplicando $\oint \mathbf{E}\cdot d\mathbf{l} = -d\Phi_B/dt$ a círculos de raio $r$, obtém-se
$$E_\phi(r) = -\frac{r}{2}\frac{dB}{dt} \quad (r \le R), \qquad E_\phi(r) = -\frac{R^2}{2r}\frac{dB}{dt} \quad (r > R).$$
Observe que fora do solenoide ($r > R$), $\mathbf{B} = \mathbf{0}$ localmente, mas o campo elétrico induzido é estritamente não nulo!

## Definição

O fluxo magnético $\Phi_B = \int_S \mathbf{B}\cdot d\mathbf{A}$ tem unidade SI weber ($\text{Wb} = \text{T}\cdot\text{m}^2 = \text{V}\cdot\text{s}$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}\cdot\text{I}^{-1}$). A força eletromotriz $\mathcal{E}$ tem unidade SI volt ($\text{V} = \text{Wb/s}$). A orientação segue a regra da mão direita: curvar os dedos da mão direita ao longo da direção escolhida do circuito $d\mathbf{l}$ define a normal positiva à superfície $\hat{\mathbf{n}}$; um $\mathcal{E}$ positivo impulsiona corrente ao longo de $d\mathbf{l}$. Na forma diferencial, a lei de Faraday é $\nabla \times \mathbf{E} = -\partial\mathbf{B}/\partial t$.

## Dedução

Parta da lei integral $\oint_C \mathbf{E}\cdot d\mathbf{l} = -\frac{d}{dt}\int_S \mathbf{B}\cdot d\mathbf{A}$ para um contorno fechado estacionário $C = \partial S$. Como $S$ não se move no tempo, a derivada temporal passa para dentro da integral de superfície como derivada parcial:
$$\oint_C \mathbf{E}\cdot d\mathbf{l} = -\int_S \frac{\partial \mathbf{B}}{\partial t}\cdot d\mathbf{A}.$$
Aplicando o teorema de Stokes $\oint_C \mathbf{E}\cdot d\mathbf{l} = \int_S (\nabla\times\mathbf{E})\cdot d\mathbf{A}$, obtém-se
$$\int_S \left(\nabla\times\mathbf{E} + \frac{\partial\mathbf{B}}{\partial t}\right)\cdot d\mathbf{A} = 0.$$
Como $S$ é arbitrária, a forma diferencial local $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ deve valer em todos os pontos. Diferentemente da eletrostática ($\nabla\times\mathbf{E} = \mathbf{0}$), um campo magnético variável torna $\mathbf{E}$ não conservativo, de modo que nenhum potencial escalar unívoco $V$ pode descrever a tensão induzida no circuito.

## Exemplo resolvido

Uma bobina circular de $N = 50$ espiras e raio $R = 0,20\text{ m}$ está perpendicular ($\theta = 0^\circ$) a um campo magnético uniforme que aumenta linearmente de $B_1 = 0,15\text{ T}$ até $B_2 = 0,65\text{ T}$ em $\Delta t = 0,25\text{ s}$. Determine o módulo da força eletromotriz induzida $|\mathcal{E}|$ e o módulo do campo elétrico induzido $E$ ao longo do fio da bobina.

1. Taxa de variação do campo: $dB/dt = (0,65 - 0,15)/0,25 = 2,0\text{ T/s}$.
2. Área de uma espira: $A = \pi R^2 = \pi(0,20)^2 = 0,04\pi \approx 0,12566\text{ m}^2$.
3. Módulo da força eletromotriz induzida:
$$|\mathcal{E}| = N A \left|\frac{dB}{dt}\right| = (50)(0,04\pi\text{ m}^2)(2,0\text{ T/s}) = 4\pi \approx 12,57\text{ V}.$$
4. Campo elétrico induzido tangencial ao longo do fio ($E \cdot 2\pi R = |\mathcal{E}|/N$):
$$E = \frac{R}{2}\left|\frac{dB}{dt}\right| = \frac{0,20\text{ m}}{2}(2,0\text{ T/s}) = 0,20\text{ V/m}.$$
Verificação de unidades: $\text{m}^2\cdot(\text{T/s}) = \text{Wb/s} = \text{V}$, e $\text{m}\cdot(\text{T/s}) = \text{V/m}$.

## Casos limites e validade

- **Limite estático ($\partial\mathbf{B}/\partial t \to \mathbf{0}$):** $\nabla\times\mathbf{E} = \mathbf{0}$ e $\mathcal{E} = 0$, recuperando a eletrostática conservativa e as regras usuais de Kirchhoff para circuitos.
- **Limite de correntes parasitas em alta frequência:** Em condutores espessos em alta frequência, as correntes induzidas criam campos magnéticos secundários que se opõem à variação de fluxo aplicada, restringindo a penetração do fluxo à profundidade pelicular $\delta$.

### Erro comum

Pensar que um fluxo magnético *constante* enorme gera uma força eletromotriz induzida grande (apenas a *taxa de variação* $d\Phi_B/dt$ induz força eletromotriz), ou atribuir uma diferença de potencial escalar unívoca entre dois pontos de um circuito que enlaça fluxo magnético variável, quando dois voltímetros ligados em lados opostos do solenoide na verdade leem tensões diferentes.

## Conceitos relacionados

Esta aula se baseia na lei circuital de Ampère e no rotacional magnetostático e no rotacional de um campo plano. Ela fornece a base para a lei de Lenz e a força eletromotriz de movimento, a autoindutância e a energia do campo magnético e as equações de Maxwell na forma diferencial.
