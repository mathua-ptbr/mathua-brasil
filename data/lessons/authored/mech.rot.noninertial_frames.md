# Referenciais girantes e forças fictícias

Fique sobre um carrossel em rotação e solte uma bola: um observador no solo vê a bola deslizar em linha reta com velocidade constante, mas, do seu ponto de vista girante, ela parece desviar-se para fora e para o lado como se fosse empurrada por mãos invisíveis. Aplicar as leis de Newton dentro de um referencial não inercial que gira com velocidade angular $\boldsymbol{\Omega}$ introduz forças inerciais (fictícias) exatas — centrífuga, de Coriolis e de Euler — que explicam completamente a aceleração do próprio referencial.

## Definição

Seja o referencial $S$ inercial e o referencial $S'$ com a mesma origem, girando com velocidade angular $\boldsymbol{\Omega}(t)$ ($\text{rad/s}$, dimensão $[T]^{-1}$). Para qualquer vetor $\mathbf{Q}$, o teorema do transporte relaciona suas derivadas temporais em $S$ e em $S'$:
$$\left(\frac{d\mathbf{Q}}{dt}\right)_{S} = \left(\frac{d\mathbf{Q}}{dt}\right)_{S'} + \boldsymbol{\Omega} \times \mathbf{Q}.$$
Para uma partícula de massa $m > 0$ ($\text{kg}$) na posição $\mathbf{r}$ ($\text{m}$) com velocidade no referencial girante $\mathbf{v}' = (d\mathbf{r}/dt)_{S'}$ ($\text{m/s}$) e aceleração no referencial girante $\mathbf{a}' = (d\mathbf{v}'/dt)_{S'}$ ($\text{m/s}^2$), a equação de movimento efetiva em $S'$ é
$$m\mathbf{a}' = \mathbf{F}_{\text{real}} - 2m(\boldsymbol{\Omega} \times \mathbf{v}') - m\boldsymbol{\Omega} \times (\boldsymbol{\Omega} \times \mathbf{r}) - m(\dot{\boldsymbol{\Omega}} \times \mathbf{r}).$$

## Força centrífuga e gravidade efetiva

A força centrífuga, dirigida para fora, é $\mathbf{F}_{\text{cf}} = -m\boldsymbol{\Omega} \times (\boldsymbol{\Omega} \times \mathbf{r}) = m\Omega^2 \mathbf{r}_\perp$, em que $\mathbf{r}_\perp$ aponta radialmente para fora, perpendicularmente ao eixo de rotação. Ela age mesmo sobre uma partícula em repouso em $S'$ ($\mathbf{v}' = \mathbf{0}$), deriva do potencial centrífugo $U_{\text{cf}} = -\frac{1}{2}m\Omega^2 r_\perp^2$ e reduz a gravidade aparente no equador da Terra em $\Omega^2 R_E \approx 0{,}034\text{ m/s}^2$.

## Forças fictícias de Coriolis e de Euler

A força de Coriolis $\mathbf{F}_{\text{Cor}} = -2m(\boldsymbol{\Omega} \times \mathbf{v}')$ age apenas sobre partículas que se movem em relação ao referencial girante e é estritamente perpendicular a $\mathbf{v}'$, de modo que realiza trabalho nulo em $S'$ ($\mathbf{F}_{\text{Cor}}\cdot\mathbf{v}' = 0$). Sempre que a própria taxa de rotação do referencial varia ($\dot{\boldsymbol{\Omega}} \neq \mathbf{0}$), surge também a força de Euler (azimutal) tangencial $\mathbf{F}_{\text{Euler}} = -m(\dot{\boldsymbol{\Omega}} \times \mathbf{r})$.

## Potencial efetivo e equilíbrio em trilhos girantes

Em um referencial que gira de forma constante ($\dot{\boldsymbol{\Omega}} = \mathbf{0}$), somar $U_{\text{cf}} = -\frac{1}{2}m\Omega^2 r_\perp^2$ aos potenciais conservativos reais fornece o potencial efetivo $U_{\text{eff}}$. Uma conta em um aro vertical liso em rotação ou em uma tigela parabólica fica em equilíbrio onde $\nabla U_{\text{eff}} = \mathbf{0}$, e um líquido girando em um balde assume a superfície parabólica $z(r) = z_0 + \Omega^2 r^2/(2g)$.

## Dedução

Aplique o teorema do transporte ao vetor posição $\mathbf{r}$:
$$\mathbf{v}_S = \mathbf{v}' + \boldsymbol{\Omega} \times \mathbf{r}.$$
Aplique o teorema do transporte uma segunda vez a $\mathbf{v}_S$:
$$\mathbf{a}_S = \left(\frac{d}{dt}\right)_{S'}(\mathbf{v}' + \boldsymbol{\Omega}\times\mathbf{r}) + \boldsymbol{\Omega}\times(\mathbf{v}' + \boldsymbol{\Omega}\times\mathbf{r}) = \mathbf{a}' + 2\boldsymbol{\Omega}\times\mathbf{v}' + \boldsymbol{\Omega}\times(\boldsymbol{\Omega}\times\mathbf{r}) + \dot{\boldsymbol{\Omega}}\times\mathbf{r}.$$
Substituindo $\mathbf{F}_{\text{real}} = m\mathbf{a}_S$ e passando os três termos de aceleração do referencial para o lado direito, obtém-se a equação de movimento exata no referencial girante para $m\mathbf{a}'$.

## Exemplo resolvido

Um prato giratório roda de forma constante no sentido anti-horário em torno do eixo vertical $+z$ com $\boldsymbol{\Omega} = (0, 0, 3)\text{ rad/s}$ ($\dot{\boldsymbol{\Omega}} = \mathbf{0}$). Um disco de massa $m = 2\text{ kg}$ está em $\mathbf{r} = (4, 0, 0)\text{ m}$ e se move radialmente para fora sobre o prato com $\mathbf{v}' = (5, 0, 0)\text{ m/s}$. Determine a força centrífuga e a força de Coriolis no referencial do prato.

Calcule a força centrífuga: $\mathbf{F}_{\text{cf}} = m\Omega^2\mathbf{r}_\perp = (2\text{ kg})(3\text{ rad/s})^2(4\hat{\mathbf{i}}\text{ m}) = 72\hat{\mathbf{i}}\text{ N}$ (para fora). Calcule a força de Coriolis: $\boldsymbol{\Omega}\times\mathbf{v}' = (3\hat{\mathbf{k}})\times(5\hat{\mathbf{i}}) = 15\hat{\mathbf{j}}\text{ m/s}^2$, logo
$$\mathbf{F}_{\text{Cor}} = -2m(\boldsymbol{\Omega}\times\mathbf{v}') = -2(2)(15\hat{\mathbf{j}}) = -60\hat{\mathbf{j}}\text{ N}.$$
Verificação dimensional: $(\text{kg})(\text{s}^{-1})(\text{m/s}) = \text{kg}\cdot\text{m/s}^2 = \text{N}$.

## Casos limites e validade

Quando $\boldsymbol{\Omega} = \mathbf{0}$ e $\dot{\boldsymbol{\Omega}} = \mathbf{0}$, as três forças fictícias se anulam e retorna-se à lei inercial de Newton $m\mathbf{a}' = \mathbf{F}_{\text{real}}$. Se $\mathbf{v}' = \mathbf{0}$, então $\mathbf{F}_{\text{Cor}} = \mathbf{0}$, enquanto $\mathbf{F}_{\text{cf}}$ permanece ativa. Forças fictícias não têm corpo físico de origem e, portanto, não têm par de reação pela terceira lei de Newton; se a origem de $S'$ também transladar com aceleração $\mathbf{A}_0$, deve-se incluir um termo uniforme extra $-m\mathbf{A}_0$.

### Erro comum

Os estudantes frequentemente desenham, no mesmo diagrama de corpo livre, tanto uma força centrípeta dirigida para dentro quanto uma força centrífuga dirigida para fora. Nunca misture referenciais: no referencial inercial, forças reais dirigidas para dentro produzem $m a_c$ (sem força centrífuga); no referencial girante, $a' = 0$ para um corpo que gira junto, pois as forças reais dirigidas para dentro equilibram a força centrífuga dirigida para fora.

## Conceitos relacionados

Esta aula se apoia em Aceleração em coordenadas polares e cilíndricas e em Torque e momento angular de uma partícula. Ela prepara diretamente o desvio de Coriolis e o movimento de Foucault.
