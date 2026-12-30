# Transporte, estiramento e difusão viscosa da vorticidade

Tomando o rotacional da equação de momento de Navier-Stokes, obtém-se a equação de transporte da vorticidade. A vorticidade se move com o fluido, é estirada e inclinada pelos gradientes de velocidade, pode ser gerada baroclinicamente e se difunde pela viscosidade. No escoamento bidimensional, o termo de estiramento se anula e a vorticidade se comporta como um escalar que se difunde, enquanto em três dimensões o estiramento de vórtices pode amplificar a vorticidade e impulsionar a cascata de energia. O estiramento de vórtices e a difusão viscosa determinam a faixa de escalas no escoamento turbulento.

## Estiramento da vorticidade por gradientes de velocidade

A equação da vorticidade para escoamento incompressível de viscosidade constante é
$$\frac{D\boldsymbol{\omega}}{Dt} = (\boldsymbol{\omega}\cdot\nabla)\mathbf{u} + \nu\nabla^2\boldsymbol{\omega}.$$
O termo de estiramento $(\boldsymbol{\omega}\cdot\nabla)\mathbf{u}$ amplifica e inclina a vorticidade. Para um tubo de vórtice alinhado com z tendo $\omega_z = 100\text{ s}^{-1}$ e deformação axial $\partial w/\partial z = 5\text{ s}^{-1}$, a contribuição do estiramento para a derivada material é $\omega_z\partial w/\partial z = 100(5) = 500\text{ s}^{-2}$. A deformação axial positiva estira o tubo e aumenta sua vorticidade; a incompressibilidade exige contração radial para equilibrar $\partial w/\partial z$, concentrando o núcleo do vórtice.

## Difusão viscosa de um modo de vorticidade

Na ausência de estiramento, a vorticidade se difunde de acordo com $\partial_t\omega = \nu\nabla^2\omega$. Um modo de Fourier senoidal $\omega = \omega_0\sin(ky)$ decai como $\omega/\omega_0 = \exp(-\nu k^2 t)$. Com viscosidade cinemática $\nu = 15\text{ mm}^2/\text{s} = 15\times10^{-6}\text{ m}^2/\text{s}$, número de onda $k = 40\text{ m}^{-1}$ e tempo $t = 0.200\text{ s}$, o expoente é $-\nu k^2 t = -(15\times10^{-6})(1600)(0.200) = -0.0048$, restando $100e^{-0.0048} = 99.52\%$ da vorticidade inicial. Números de onda mais altos decaem muito mais rápido porque a taxa de decaimento escala como $k^2$, de modo que a viscosidade suaviza seletivamente as menores escalas.

## Tempo de difusão viscosa da vorticidade

Uma camada de cisalhamento ou estrutura de vórtice de comprimento característico $L$ perde sua vorticidade por difusão viscosa na escala de tempo $\tau_\nu \sim L^2/\nu$. Com $L = 10\text{ mm}$ e $\nu = 15\text{ mm}^2/\text{s}$, usando unidades consistentes em milímetros, obtém-se
$$\tau_\nu = \frac{L^2}{\nu} = \frac{(10\text{ mm})^2}{15\text{ mm}^2/\text{s}} = 6.67\text{ s}.$$
Essa estimativa ignora o estiramento e as fontes de contorno e é precisa em ordem de magnitude. Na água com $\nu = 1\text{ mm}^2/\text{s}$, a mesma estrutura de $10\text{ mm}$ se difunde em cerca de $100\text{ s}$, o que explica por que pequenos vórtices persistem mais tempo em líquidos de baixa viscosidade do que a intuição ingênua sugere.

## Definições e equações governantes

Para um fluido newtoniano incompressível com densidade e viscosidade constantes, a equação de momento é $\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u} = -(1/\rho)\nabla p + \nu\nabla^2\mathbf{u}$. Tomando o rotacional e usando $\nabla\times(\mathbf{u}\cdot\nabla\mathbf{u}) = (\mathbf{u}\cdot\nabla)\boldsymbol{\omega} - (\boldsymbol{\omega}\cdot\nabla)\mathbf{u}$ juntamente com a identidade de incompressibilidade $\nabla\times(\nabla\times\mathbf{u}) = -\nabla^2\mathbf{u}$, obtém-se a equação de transporte da vorticidade $\partial_t\boldsymbol{\omega} + (\mathbf{u}\cdot\nabla)\boldsymbol{\omega} = (\boldsymbol{\omega}\cdot\nabla)\mathbf{u} + \nu\nabla^2\boldsymbol{\omega}$, ou $D\boldsymbol{\omega}/Dt = (\boldsymbol{\omega}\cdot\nabla)\mathbf{u} + \nu\nabla^2\boldsymbol{\omega}$. O gradiente de pressão desaparece porque o rotacional de um gradiente é zero para densidade constante, de modo que a pressão não pode gerar vorticidade no interior de um fluido incompressível; a vorticidade vem de contornos, condições iniciais ou rotacionais de forças de corpo. No escoamento bidimensional, $\boldsymbol{\omega}$ é perpendicular ao plano e $\nabla\mathbf{u}$ está no plano, então $(\boldsymbol{\omega}\cdot\nabla)\mathbf{u} = 0$ e a vorticidade satisfaz uma equação pura de advecção-difusão. Em três dimensões, o termo de estiramento e inclinação pode amplificar a vorticidade e é o mecanismo por trás do estiramento de vórtices na turbulência. O termo viscoso $\nu\nabla^2\boldsymbol{\omega}$ espalha a vorticidade para o fluido vizinho a uma taxa proporcional a $\nu$, dando uma escala de tempo difusiva $L^2/\nu$.

## Dedução

Comece pela identidade vetorial para o rotacional da aceleração convectiva. Para velocidade com divergente nulo, $\nabla\times(\mathbf{u}\cdot\nabla\mathbf{u}) = (\mathbf{u}\cdot\nabla)\boldsymbol{\omega} - (\boldsymbol{\omega}\cdot\nabla)\mathbf{u}$; subtraia isso do rotacional de $\partial_t\mathbf{u}$ e do termo viscoso para obter a equação material da vorticidade. Para um único modo de Fourier $\omega = \omega_0 e^{iky - \nu k^2 t}$ da equação de difusão, cada derivada temporal traz um fator $-\nu k^2$ e cada derivada espacial segunda traz $-k^2$, de modo que o modo decai exponencialmente com taxa $\nu k^2$. Um modo senoidal real $\sin(ky)$ é a parte imaginária desse modo complexo e compartilha o mesmo fator de decaimento. O tempo de difusão $L^2/\nu$ decorre do equilíbrio entre $\partial_t\omega \sim \omega/\tau$ e $\nu\partial_{yy}\omega \sim \nu\omega/L^2$: igualando os dois termos, obtém-se $\tau \sim L^2/\nu$. O fator exato depende da geometria e das condições de contorno, mas a escala é robusta.

## Exemplo resolvido

Um tubo de vórtice alinhado com z tem vorticidade $100\text{ s}^{-1}$ e deformação axial $\partial w/\partial z = 5\text{ s}^{-1}$. Encontre sua contribuição de estiramento. Um modo de vorticidade com $\nu = 15\text{ mm}^2/\text{s}$, $k = 40\text{ m}^{-1}$, $t = 0.200\text{ s}$ decai viscosamente; encontre a porcentagem restante. Estime também o tempo de difusão para $L = 10\text{ mm}$ e $\nu = 15\text{ mm}^2/\text{s}$.
1. Estiramento: $(\omega\cdot\nabla)\mathbf{u} = \omega_z\partial w/\partial z = 100(5) = 500\text{ s}^{-2}$.
2. Expoente de difusão: $\nu k^2 t = (15\times10^{-6})(40^2)(0.200) = 0.0048$.
3. Fração restante: $100e^{-0.0048} = 99.52\%$.
4. Tempo de difusão: $\tau = L^2/\nu = (10^2)/(15) = 6.67\text{ s}$ com L em mm e nu em mm²/s.
Os três cálculos separam o estiramento, a amplitude da difusão e a escala de tempo da difusão.

## Contraexemplo

Um estudante afirma que a vorticidade é conservada no escoamento invíscido assim como a circulação. Em um escoamento invíscido tridimensional com estiramento de vórtices, um tubo de vórtice material se intensifica à medida que se estira, de modo que o módulo da vorticidade não é conservado, embora a circulação em torno de um laço material seja. A vorticidade como fluxo por área cresce enquanto a área diminui. Outro contraexemplo ao ignorar os contornos é o escoamento bidimensional inicialmente irrotacional: a condição de não deslizamento viscosa em uma parede em movimento gera vorticidade no contorno, e essa vorticidade se difunde para o interior, produzindo um campo de vorticidade não nulo mesmo sem qualquer vorticidade inicial ou rotacional de força de corpo. A vorticidade interior não é criada espontaneamente em um fluido incompressível, mas os contornos podem fornecê-la.

## Erro comum

Descartar o termo de estiramento no escoamento tridimensional remove o principal mecanismo de amplificação da vorticidade e representa incorretamente a transferência de energia turbulenta. Aplicar a intuição bidimensional de que a vorticidade é um escalar passivo em 3D é inválido sempre que $\boldsymbol{\omega}\cdot\nabla\mathbf{u} \ne 0$. Na fórmula de decaimento por difusão, esquecer que o número de onda $k$ entra ao quadrado torna as taxas de decaimento erradas pelo fator do número de onda. Usar comprimento em milímetros com viscosidade em m²/s sem converter dá tempos de difusão errados por $10^{-6}$.

## Conceitos relacionados

Esta aula se baseia em Campo de vorticidade e escoamento irrotacional e em Equações de Navier-Stokes para fluidos newtonianos. Ela fornece a base para a teoria da turbulência, a dinâmica de vórtices e a cascata de enstrofia.
