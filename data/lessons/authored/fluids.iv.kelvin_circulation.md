# Teorema da circulação de Kelvin e vorticidade de Helmholtz

O teorema da circulação de Kelvin afirma que a circulação ao longo de uma curva fechada material é conservada em escoamento invíscido barotrópico sob forças de corpo conservativas. Os teoremas do vórtice de Helmholtz são as consequências locais: as linhas de vórtice movem-se com o fluido, os tubos de vórtice preservam sua intensidade e, em escoamento incompressível, o estiramento de um tubo de vórtice intensifica sua vorticidade. Juntos, esses resultados explicam por que a vorticidade é gerada principalmente nas fronteiras e pelo desalinhamento baroclínico entre pressão e densidade, e não espontaneamente no interior.

## Conservação da circulação de Kelvin sob variação de área

O teorema de Kelvin diz que $d\Gamma/dt = 0$ para um laço material quando a viscosidade está ausente, a densidade depende apenas da pressão (barotrópico) e as forças de corpo são conservativas. Para um pequeno laço que encerra vorticidade uniforme $\omega$ sobre uma área $A$, $\Gamma = \omega A$ é preservado, logo $\omega_2 = \omega_1 A_1/A_2$. Se um laço de fluido de área $100\text{ cm}^2$ com vorticidade $100\text{ s}^{-1}$ é comprimido incompressivelmente até a área $50\text{ cm}^2$, a nova vorticidade é $100(100/50) = 200\text{ s}^{-1}$. Contrair um vórtice aumenta seu giro, o mesmo mecanismo que faz um patinador girar mais rápido quando recolhe os braços.

## Estiramento de tubo de vórtice de Helmholtz

O segundo teorema de Helmholtz afirma que as linhas de vórtice são linhas materiais em escoamento invíscido. Para um tubo de vórtice incompressível de comprimento $L$ e área de seção transversal $A$, a conservação do volume ao longo do tubo dá $AL = \text{const}$, enquanto o teorema de Kelvin dá $\omega A = \text{const}$. Eliminando a área, obtém-se $\omega_2/\omega_1 = L_2/L_1$. Se um tubo de vórtice de vorticidade $100\text{ s}^{-1}$ e comprimento $1,0\text{ m}$ se estica até $3,0\text{ m}$, sua nova vorticidade é $100(3,0/1,0) = 300\text{ s}^{-1}$. Esse mecanismo converte deformação de grande escala em vorticidade intensa de pequena escala em escoamentos turbulentos e tornados.

## Geração baroclínica de circulação

Quando os gradientes de densidade e de pressão não são paralelos, por exemplo através de uma onda de choque ou de uma interface aquecida, o termo baroclínico na equação da vorticidade pode criar circulação. Para um laço material de área $A$, a taxa de geração de circulação é
$$\frac{d\Gamma}{dt} = A\frac{|\nabla\rho\times\nabla p|}{\rho^2} = A\frac{|\nabla\rho||\nabla p|\sin\theta}{\rho^2}.$$
Com $|\nabla\rho| = 10\text{ kg/m}^4$, $|\nabla p| = 1000\text{ Pa/m}$, ângulo $\theta = 30^\circ$, densidade $1000\text{ kg/m}^3$ e área $1\text{ m}^2$, a magnitude da geração é $10(1000)(0,5)/10^6 = 0,0050\text{ m}^2/\text{s}^2$. Gradientes paralelos dão fonte baroclínica nula; escoamento barotrópico é precisamente o caso em que a densidade é função apenas da pressão, de modo que o produto vetorial se anula.

## Definições e equações governantes

Seja $C(t)$ uma curva fechada material que se move com um fluido invíscido. A circulação é $\Gamma(t) = \oint_{C(t)}\mathbf{u}\cdot d\mathbf{l}$. Derivando com a regra de Leibniz e usando a equação de Euler $\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u} = -\nabla p/\rho - \nabla\Phi_g$, obtém-se $d\Gamma/dt = \oint_{C(t)}[-\nabla p/\rho - \nabla\Phi_g]\cdot d\mathbf{l} + \oint \mathbf{u}\cdot d(\partial_t\mathbf{x} + \dots)$. O termo da força de corpo se anula porque a integral de laço de $\nabla\Phi_g$ é zero. O termo de pressão é $-\oint (1/\rho)\nabla p\cdot d\mathbf{l}$. Se $\rho$ é função apenas de $p$ (barotrópico), então $(1/\rho)\nabla p = \nabla\int dp/\rho$ é um gradiente e sua integral de laço se anula, logo $d\Gamma/dt = 0$. Se a densidade depende de outra variável, como entropia ou composição, o integrando não é um gradiente; pelo teorema de Stokes, a fonte é $\int (\nabla\rho\times\nabla p)/\rho^2\cdot d\mathbf{A}$ com sinal dependendo da orientação. Os teoremas de Helmholtz decorrem da aplicação do teorema de Kelvin a pequenos laços materiais: se um laço não encerra vorticidade inicialmente, ele continua a não encerrar nenhuma, logo as linhas de vórtice são materiais; e a circulação $\omega A$ em torno de um tubo de vórtice é constante, enquanto a incompressibilidade $AL = \text{const}$ liga o estiramento ao crescimento da vorticidade.

## Dedução

Derive $\Gamma = \oint \mathbf{u}\cdot d\mathbf{l}$ ao longo de um laço material. A derivada material do elemento de linha é $D(d\mathbf{l})/Dt = (d\mathbf{l}\cdot\nabla)\mathbf{u}$, logo $d\Gamma/dt = \oint [D\mathbf{u}/Dt\cdot d\mathbf{l} + \mathbf{u}\cdot(d\mathbf{l}\cdot\nabla)\mathbf{u}] = \oint D\mathbf{u}/Dt\cdot d\mathbf{l}$, pois o segundo termo é a integral de laço do gradiente de $\frac{1}{2}|\mathbf{u}|^2$. Substituindo a equação de Euler, obtém-se $\oint (-\nabla p/\rho - \nabla\Phi_g)\cdot d\mathbf{l}$. O termo da gravidade integra a zero. Para um fluido barotrópico, defina $h$ com $\nabla h = \nabla p/\rho$; o termo de pressão é um gradiente e integra a zero, provando o teorema de Kelvin. Para um pequeno laço de área $A$ e normal $\mathbf{n}$, o teorema de Stokes converte o termo de pressão em $\int \nabla\times(-\nabla p/\rho)\cdot d\mathbf{A} = \int (\nabla\rho\times\nabla p)/\rho^2\cdot d\mathbf{A}$. Tomando as magnitudes, obtém-se a taxa baroclínica enunciada. Para um tubo de vórtice fino de comprimento $L$ e área de seção transversal $A$, Kelvin dá $\Gamma = \omega A$ constante e a incompressibilidade do volume do tubo dá $AL$ constante; dividindo, obtém-se $\omega \propto L/A$ ou, eliminando $A$, $\omega_2/\omega_1 = L_2/L_1$.

## Exemplo resolvido

Um tubo de vórtice em escoamento invíscido incompressível tem vorticidade $100\text{ s}^{-1}$, comprimento $1\text{ m}$ e área $100\text{ cm}^2$. Ele se estica até o comprimento $3\text{ m}$. Encontre sua nova vorticidade e área. Calcule também a geração baroclínica para gradientes $10\text{ kg/m}^4$ e $1000\text{ Pa/m}$ a $30^\circ$, densidade $1000\text{ kg/m}^3$ e área $1\text{ m}^2$.
1. Circulação: $\Gamma = \omega A = 100 \times 0,01 = 1,0\text{ m}^2/\text{s}$.
2. Nova área a partir do volume do tubo: $A_2 = A_1(L_1/L_2) = 100/3 = 33,33\text{ cm}^2$.
3. Nova vorticidade a partir da circulação: $\omega_2 = \Gamma/A_2 = 1,0/(33,33\times10^{-4}) = 300\text{ s}^{-1}$, coincidindo com $100(3/1)$.
4. Taxa baroclínica: $d\Gamma/dt = 1(10)(1000)\sin 30^\circ/1000^2 = 0,0050\text{ m}^2/\text{s}^2$.
O resultado do tubo de vórtice pressupõe escoamento invíscido incompressível e núcleo de vórtice uniforme.

## Contraexemplo

O teorema de Kelvin não se aplica em um fluido viscoso nem através de uma onda de choque curva. Um estudante que advecta um laço material através de uma camada limite de parede estacionária espera que sua circulação permaneça constante, mas o cisalhamento na parede e a viscosidade geram e difundem vorticidade. Em uma onda de choque, o salto de Rankine-Hugoniot produz gradientes de entropia e vorticidade baroclínica atrás do choque curvo, ainda que o escoamento a montante seja uniforme e irrotacional; supor variações nulas de circulação deixaria de captar a vorticidade gerada pelo choque. Esses são contraexemplos à aplicação da lei de conservação de Kelvin fora de suas hipóteses de escoamento invíscido, barotrópico e suave.

## Erro comum

Um erro comum é afirmar que a vorticidade é conservada, quando a quantidade conservada é a circulação em torno de um laço material; para um laço que se estica, a própria vorticidade aumenta mesmo em escoamento invíscido, porque a área diminui. Outro erro é aplicar o teorema de Kelvin a um laço geométrico fixo em vez de um laço material; um laço fixo em escoamento não estacionário pode ter sua circulação alterada à medida que vórtices o atravessam. Por fim, ignorar o termo baroclínico em escoamentos não barotrópicos com gradientes de densidade produzidos por aquecimento ou mistura deixa de captar uma importante fonte de vorticidade.

## Conceitos relacionados

Esta aula se apoia nas equações de Euler, na circulação de fluido e no teorema de Stokes. Ela fornece a base para a dinâmica de vórtices invíscidos, o estiramento turbulento de vórtices e a equação de transporte da vorticidade.
