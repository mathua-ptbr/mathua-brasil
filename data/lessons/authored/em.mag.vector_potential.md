# Potencial vetor magnético e gauge de Coulomb

Como monopolos magnéticos nunca foram observados, as linhas de campo magnético nunca começam nem terminam—o que é expresso matematicamente pela lei de Gauss para o magnetismo, válida universalmente, $\nabla \cdot \mathbf{B} = 0$. O cálculo vetorial garante que qualquer campo vetorial com divergente nulo pode ser escrito como o rotacional de outro campo vetorial $\mathbf{A}$, chamado de potencial vetor magnético. Diferentemente do potencial elétrico escalar, $\mathbf{A}$ não é único: adicionar o gradiente de qualquer função escalar suave deixa $\mathbf{B} = \nabla \times \mathbf{A}$ inalterado. Fixar essa liberdade com a condição de gauge de Coulomb $\nabla \cdot \mathbf{A} = 0$ transforma a lei de Ampère em uma equação de Poisson vetorial limpa, diretamente análoga à eletrostática.

## Cálculo do campo magnético a partir do rotacional do potencial vetor

Dado um potencial vetor magnético $\mathbf{A}(x, y, z) = (A_x, A_y, A_z)$ em coordenadas cartesianas, o campo magnético é obtido tomando-se o seu rotacional:
$$\mathbf{B} = \nabla \times \mathbf{A} = \left(\frac{\partial A_z}{\partial y} - \frac{\partial A_y}{\partial z}\right)\hat{\mathbf{x}} + \left(\frac{\partial A_x}{\partial z} - \frac{\partial A_z}{\partial x}\right)\hat{\mathbf{y}} + \left(\frac{\partial A_y}{\partial x} - \frac{\partial A_x}{\partial y}\right)\hat{\mathbf{z}}.$$
Para um potencial plano $\mathbf{A} = (A_x(x,y), A_y(x,y), 0)$, o campo magnético aponta puramente ao longo de $\hat{\mathbf{z}}$ com $B_z = \partial A_y/\partial x - \partial A_x/\partial y$.

## Fluxo magnético via teorema de Stokes aplicado ao potencial vetor

Integrando $\mathbf{B} = \nabla \times \mathbf{A}$ sobre qualquer superfície aberta $S$ delimitada pelo contorno fechado $C = \partial S$ e aplicando o teorema de Stokes, o fluxo magnético se converte em uma integral de linha fechada de $\mathbf{A}$:
$$\Phi_B = \int_S \mathbf{B} \cdot d\mathbf{A} = \oint_C \mathbf{A} \cdot d\mathbf{l}.$$
Isso mostra que mesmo fora de um longo solenoide ideal, onde $\mathbf{B} = \mathbf{0}$, o potencial vetor $\mathbf{A}$ permanece não nulo ($A_\phi = \Phi_B/(2\pi r)$), produzindo deslocamentos de fase quânticos observáveis no efeito Aharonov-Bohm.

## Potencial vetor de campo uniforme e verificação do gauge de Coulomb

Um campo magnético uniforme $\mathbf{B} = B_0 \hat{\mathbf{z}}$ pode ser representado no gauge de Coulomb simétrico por
$$\mathbf{A} = \frac{1}{2}(\mathbf{B} \times \mathbf{r}) = -\frac{1}{2} B_0 y\,\hat{\mathbf{x}} + \frac{1}{2} B_0 x\,\hat{\mathbf{y}} = \frac{1}{2} B_0 r\,\hat{\boldsymbol{\phi}},$$
ou no gauge de Landau por $\mathbf{A}' = B_0 x\,\hat{\mathbf{y}}$. Ambos satisfazem $\nabla \times \mathbf{A} = B_0 \hat{\mathbf{z}}$ e a condição de gauge de Coulomb $\nabla \cdot \mathbf{A} = 0$, diferindo apenas pelo gradiente de $\Lambda = \frac{1}{2} B_0 x y$.

## Definição

O potencial vetor magnético $\mathbf{A}(\mathbf{r})$ é qualquer campo vetorial que satisfaça $\mathbf{B} = \nabla \times \mathbf{A}$. Sua unidade no SI é tesla-metro ($\text{T}\cdot\text{m} = \text{Wb/m} = \text{V}\cdot\text{s/m} = \text{kg}\cdot\text{m}/(\text{A}\cdot\text{s}^2)$, dimensão $\text{M}\cdot\text{L}\cdot\text{T}^{-2}\cdot\text{I}^{-1}$). Uma **transformação de gauge magnetostática** $\mathbf{A}' = \mathbf{A} + \nabla\Lambda$ deixa $\mathbf{B}$ inalterado porque $\nabla\times(\nabla\Lambda) \equiv \mathbf{0}$. O **gauge de Coulomb** impõe $\nabla\cdot\mathbf{A} = 0$.

## Dedução

Substitua $\mathbf{B} = \nabla \times \mathbf{A}$ na forma diferencial da lei de Ampère $\nabla \times \mathbf{B} = \mu_0 \mathbf{J}$ e use a identidade vetorial $\nabla \times (\nabla \times \mathbf{A}) = \nabla(\nabla \cdot \mathbf{A}) - \nabla^2 \mathbf{A}$:
$$\nabla(\nabla \cdot \mathbf{A}) - \nabla^2 \mathbf{A} = \mu_0 \mathbf{J}.$$
Escolher uma função escalar de gauge $\Lambda$ que resolva $\nabla^2 \Lambda = -\nabla\cdot\mathbf{A}_{\text{old}}$ produz um novo potencial $\mathbf{A} = \mathbf{A}_{\text{old}} + \nabla\Lambda$ que satisfaz o gauge de Coulomb $\nabla\cdot\mathbf{A} = 0$. O primeiro termo desaparece completamente, deixando três equações de Poisson escalares desacopladas:
$$\nabla^2 \mathbf{A} = -\mu_0 \mathbf{J}.$$
Para correntes localizadas que se anulam no infinito, a solução única que decai espelha a integral do potencial eletrostático, componente por componente:
$$\mathbf{A}(\mathbf{r}) = \frac{\mu_0}{4\pi} \int \frac{\mathbf{J}(\mathbf{r}')}{|\mathbf{r} - \mathbf{r}'|}\,d\tau'.$$

## Exemplo resolvido

Em uma região do espaço, o potencial vetor é $\mathbf{A}(x, y, z) = (-3 y + 2 z)\hat{\mathbf{x}} + (5 x)\hat{\mathbf{y}}\text{ mT}\cdot\text{m}$ (com coordenadas em metros). Verifique se $\mathbf{A}$ satisfaz o gauge de Coulomb e calcule $\mathbf{B} = \nabla \times \mathbf{A}$, além do fluxo magnético através de um retângulo de $2,0\text{ m} \times 3,0\text{ m}$ no plano $xy$.

1. Verificação do divergente: $\nabla\cdot\mathbf{A} = \partial(-3y + 2z)/\partial x + \partial(5x)/\partial y + 0 = 0$, logo $\mathbf{A}$ satisfaz o gauge de Coulomb.
2. Componentes do rotacional:
$$B_x = 0 - 0 = 0, \qquad B_y = \frac{\partial(-3y + 2z)}{\partial z} - 0 = 2\text{ mT}, \qquad B_z = \frac{\partial(5x)}{\partial x} - \frac{\partial(-3y + 2z)}{\partial y} = 5 - (-3) = 8\text{ mT}.$$
3. Fluxo através do retângulo no plano $xy$ ($d\mathbf{A} = dA\,\hat{\mathbf{z}}$, área $A = 6,0\text{ m}^2$):
$$\Phi_B = B_z A = (8\text{ mT})(6,0\text{ m}^2) = 48\text{ mWb} = 0,048\text{ Wb}.$$
Verificação de unidades: $(\text{mT}\cdot\text{m})/\text{m} = \text{mT}$, e $\text{mT}\cdot\text{m}^2 = \text{mWb}$.

## Casos limites e validade

- **Verificação de fluxo nulo no exterior:** Fora de um solenoide infinito de raio $R$ percorrido por fluxo interno $\Phi_B$, $A_\phi = \Phi_B/(2\pi r)$ satisfaz $\nabla\times\mathbf{A} = \frac{1}{r}\frac{\partial(r A_\phi)}{\partial r}\hat{\mathbf{z}} = \mathbf{0}$ para $r > R$, mesmo que $A_\phi \neq 0$.
- **Regime eletrodinâmico com variação temporal:** Quando os campos variam rapidamente no tempo, $\mathbf{E} = -\nabla V - \partial\mathbf{A}/\partial t$ acopla os potenciais; o gauge de Lorenz relativístico $\nabla\cdot\mathbf{A} + \frac{1}{c^2}\frac{\partial V}{\partial t} = 0$ é tipicamente preferido em relação ao gauge de Coulomb.

### Erro comum

Supor que $\mathbf{A} = \mathbf{0}$ onde quer que $\mathbf{B} = \mathbf{0}$, ou inverter a ordem da subtração em $B_z = \partial A_y/\partial x - \partial A_x/\partial y$ e, com isso, trocar o sinal do campo magnético.

## Conceitos relacionados

Esta aula se baseia na lei circuital de Ampère e no rotacional e divergente magnetostáticos. Ela fornece a base para Momentos de dipolo magnético e campos distantes e Potenciais eletrodinâmicos e gauge de Lorenz.
