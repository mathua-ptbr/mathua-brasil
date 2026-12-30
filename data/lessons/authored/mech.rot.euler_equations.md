# Equações de Euler para a dinâmica de corpos rígidos

Jogue um livro de capa dura ou uma raquete de tênis para o alto girando em torno de cada um de seus três eixos de simetria, um de cada vez: os giros em torno do eixo mais longo e do mais curto permanecem suaves e estáveis, enquanto o giro em torno do eixo intermediário inevitavelmente se inverte de ponta a ponta no ar! Essa dramática inversão no ar (o teorema de Dzhanibekov ou da raquete de tênis) é governada pelas equações de movimento não lineares acopladas de Leonhard Euler, escritas no referencial dos próprios eixos principais do corpo, onde o tensor de inércia permanece diagonal e constante.

## Definição

No referencial de eixos principais fixo ao corpo $(\hat{\mathbf{e}}_1, \hat{\mathbf{e}}_2, \hat{\mathbf{e}}_3)$ com momentos principais constantes $I_1, I_2, I_3 > 0$ ($\text{kg}\cdot\text{m}^2$), componentes da velocidade angular $(\omega_1, \omega_2, \omega_3)$ ($\text{rad/s}$) e componentes do torque externo $(\tau_1, \tau_2, \tau_3)$ ($\text{N}\cdot\text{m}$), as equações de Euler para corpos rígidos são
$$I_1\dot{\omega}_1 - (I_2 - I_3)\omega_2\omega_3 = \tau_1, \qquad I_2\dot{\omega}_2 - (I_3 - I_1)\omega_3\omega_1 = \tau_2, \qquad I_3\dot{\omega}_3 - (I_1 - I_2)\omega_1\omega_2 = \tau_3.$$

## Precessão livre de torque de um pião simétrico

Para um pião simétrico livre de torque ($\boldsymbol{\tau} = \mathbf{0}$) com $I_1 = I_2 \neq I_3$, a terceira equação de Euler dá $I_3\dot{\omega}_3 = 0$, logo $\omega_3$ é constante. As duas equações restantes se reduzem a um oscilador harmônico para $(\omega_1, \omega_2)$: $\boldsymbol{\omega}$ precessa suavemente em torno do eixo de simetria $\hat{\mathbf{e}}_3$ com a frequência de precessão no referencial do corpo
$$\Omega_p = \frac{I_3 - I_1}{I_1}\omega_3 \quad (\text{rad/s}).$$
A leve protuberância equatorial da Terra dá $(I_3 - I_1)/I_1 \approx 1/305$, prevendo um período de precessão livre de Terra rígida de aproximadamente 305 dias (estendido para $\sim 433$ dias — a oscilação de Chandler — pela elasticidade do manto e pelos oceanos).

## Instabilidade do eixo intermediário (teorema da raquete de tênis)

Considere o movimento livre de torque de um corpo rígido assimétrico ordenado com $I_1 < I_2 < I_3$. Perturbar o giro puro $\omega_k = \omega_0$ em torno do eixo $k$ produz a frequência de perturbação linearizada ao quadrado $\Omega^2 = \frac{(I_k - I_i)(I_k - I_j)}{I_i I_j}\omega_0^2$. Para o menor eixo ($k = 1$) e o maior eixo ($k = 3$), ambos os fatores têm o mesmo sinal, logo $\Omega^2 > 0$ (oscilações estáveis). Para o eixo intermediário ($k = 2$), $(I_2 - I_1) > 0$ e $(I_2 - I_3) < 0$, logo $\Omega^2 < 0$ e as perturbações crescem exponencialmente!

## Torque dinâmico em mancais para giro forçado fora dos eixos

Se os mancais forçam um corpo rígido a girar com velocidade angular constante $\boldsymbol{\omega}$ ($\dot{\boldsymbol{\omega}} = \mathbf{0}$) ao longo de um eixo que NÃO é um eixo principal, as equações de Euler fornecem o torque estacionário não nulo que os mancais devem exercer: $\tau_1 = (I_3 - I_2)\omega_2\omega_3$ (e permutações cíclicas).

## Dedução

No referencial inercial do espaço, $\boldsymbol{\tau} = (d\mathbf{L}/dt)_{\text{espaço}}$. Transformar a derivada de um vetor para o referencial do corpo em rotação com velocidade $\boldsymbol{\omega}$ dá
$$\boldsymbol{\tau} = \left(\frac{d\mathbf{L}}{dt}\right)_{\text{corpo}} + \boldsymbol{\omega} \times \mathbf{L}.$$
Na base dos eixos principais, $\mathbf{L} = (I_1\omega_1, I_2\omega_2, I_3\omega_3)$ com $I_k$ constantes, logo $(d\mathbf{L}/dt)_{\text{corpo}} = (I_1\dot{\omega}_1, I_2\dot{\omega}_2, I_3\dot{\omega}_3)$. Expandir a primeira componente de $\boldsymbol{\omega}\times\mathbf{L}$ dá $\omega_2(I_3\omega_3) - \omega_3(I_2\omega_2) = -(I_2 - I_3)\omega_2\omega_3$, produzindo $I_1\dot{\omega}_1 - (I_2 - I_3)\omega_2\omega_3 = \tau_1$ e seus parceiros cíclicos.

## Exemplo resolvido

Um satélite assimétrico tem momentos principais $I_1 = 2\text{ kg}\cdot\text{m}^2$, $I_2 = 5\text{ kg}\cdot\text{m}^2$ e $I_3 = 8\text{ kg}\cdot\text{m}^2$. Suponha que ele gire livre de torque em um instante em que $\boldsymbol{\omega} = (4, 3, 2)\text{ rad/s}$. Calcule as acelerações angulares instantâneas $(\dot{\omega}_1, \dot{\omega}_2, \dot{\omega}_3)$.

Faça $\tau_1 = \tau_2 = \tau_3 = 0$ nas equações de Euler:
$$\dot{\omega}_1 = \frac{(I_2 - I_3)\omega_2\omega_3}{I_1} = \frac{(5 - 8)(3)(2)}{2} = \frac{-18}{2} = -9\text{ rad/s}^2,$$
$$\dot{\omega}_2 = \frac{(I_3 - I_1)\omega_3\omega_1}{I_2} = \frac{(8 - 2)(2)(4)}{5} = \frac{48}{5} = 9,6\text{ rad/s}^2,$$
$$\dot{\omega}_3 = \frac{(I_1 - I_2)\omega_1\omega_2}{I_3} = \frac{(2 - 5)(4)(3)}{8} = \frac{-36}{8} = -4,5\text{ rad/s}^2.$$
Verifique a conservação de energia ($dK/dt = \sum I_k \omega_k \dot{\omega}_k$): $2(4)(-9) + 5(3)(9,6) + 8(2)(-4,5) = -72 + 144 - 72 = 0$. Verificação dimensional: $(\text{rad/s})^2 = \text{rad/s}^2$.

## Casos limites e validade

Para um pião esférico ($I_1 = I_2 = I_3$), todos os termos cruzados se anulam e $\dot{\boldsymbol{\omega}} = \boldsymbol{\tau}/I$, coincidindo com a rotação escalar em torno de eixo fixo. Para giro puro ao longo de um único eixo principal (digamos $\omega_2 = \omega_3 = 0$), $\boldsymbol{\omega}\times\mathbf{L} = \mathbf{0}$ e nenhum torque nos mancais é necessário. Satélites reais com combustível interno oscilando ou antenas flexíveis dissipam energia cinética $K$ enquanto conservam $L^2$; consequentemente, até o giro em torno do menor eixo principal ($I_1$, $K$ máximo com $L$ fixo) acaba decaindo para o giro em torno do maior eixo principal ($I_3$, $K$ mínimo com $L$ fixo).

### Erro comum

Os estudantes frequentemente concluem que movimento livre de torque significa $\dot{\boldsymbol{\omega}} = \mathbf{0}$. Na realidade, $\boldsymbol{\tau} = \mathbf{0}$ conserva $\mathbf{L}$ no referencial do espaço e $L^2$ e $K$ no referencial do corpo, enquanto o próprio $\boldsymbol{\omega}$ geralmente varia no tempo sempre que o tensor de inércia não é esférico e $\boldsymbol{\omega}$ não coincide com os eixos principais.

## Conceitos relacionados

Esta aula se baseia em Tensor de inércia e eixos principais e Sistemas de equações diferenciais. Ela se conecta a Referenciais em rotação e forças fictícias e Mecânica lagrangiana para sistemas físicos.
