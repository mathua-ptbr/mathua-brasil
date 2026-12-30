# Torque e momento angular de uma partícula

Mesmo uma partícula que se desloca em linha reta carrega momento angular em relação a qualquer polo fora de sua trajetória, e qualquer força que empurre fora da linha radial torce esse momento angular. O torque é o análogo rotacional da força e o momento angular é o análogo rotacional do momento linear. Juntos, satisfazem $\boldsymbol{\tau} = d\mathbf{L}/dt$, explicando por que forças centrais conservam o momento angular, por que os planetas varrem áreas iguais em tempos iguais e por que uma patinadora girando acelera ao recolher os braços.

## Definição

Em relação a uma origem inercial fixa $O$, uma partícula de massa $m > 0$ ($\text{kg}$) na posição $\mathbf{r}$ ($\text{m}$) com momento $\mathbf{p} = m\mathbf{v}$ ($\text{kg}\cdot\text{m/s}$) sob a ação de uma força $\mathbf{F}$ ($\text{N}$) tem momento angular $\mathbf{L} = \mathbf{r} \times \mathbf{p}$ ($\text{kg}\cdot\text{m}^2/\text{s} = \text{J}\cdot\text{s}$, dimensão $[M][L]^2[T]^{-1}$) e torque $\boldsymbol{\tau} = \mathbf{r} \times \mathbf{F}$ ($\text{N}\cdot\text{m}$, dimensão $[M][L]^2[T]^{-2}$). As direções obedecem à regra da mão direita: sentido anti-horário no plano $xy$ corresponde a $+\hat{\mathbf{k}}$.

## Torque por produto vetorial e braço de alavanca

O módulo do torque é $\tau = r F\sin\phi = r_\perp F = r F_\perp$, em que $r_\perp = r\sin\phi$ é o braço de alavanca perpendicular de $O$ até a linha de ação de $\mathbf{F}$. Em componentes cartesianas no plano $xy$, $\tau_z = x F_y - y F_x$. Qualquer força radial que passe por $O$ tem $\mathbf{r} \parallel \mathbf{F}$ e produz torque nulo.

## Momento angular de uma partícula e parâmetro de impacto

Para uma partícula que se move no plano $xy$, $L_z = m(x v_y - y v_x) = m r_\perp v$, em que $r_\perp$ é a distância perpendicular (parâmetro de impacto $b$) de $O$ até a linha da velocidade. Em coordenadas polares, $L_z = m r^2\dot{\theta}$, ligando diretamente o momento angular à velocidade areolar $dA/dt = \frac{1}{2}r^2\dot{\theta} = L_z/(2m)$.

## Segunda lei rotacional e conservação do momento angular

Derivando $\mathbf{L}$, obtém-se $\boldsymbol{\tau} = d\mathbf{L}/dt$. Sempre que o torque resultante em relação a $O$ se anula (incluindo toda força central $\mathbf{F} = f(r)\hat{\mathbf{r}}$), $\mathbf{L}$ é estritamente conservado em módulo e direção, prendendo o movimento a um plano fixo perpendicular a $\mathbf{L}$.

## Dedução

Derive $\mathbf{L} = \mathbf{r} \times \mathbf{p}$ em relação ao tempo em um referencial inercial usando a regra do produto:
$$\frac{d\mathbf{L}}{dt} = \frac{d\mathbf{r}}{dt} \times \mathbf{p} + \mathbf{r} \times \frac{d\mathbf{p}}{dt} = \mathbf{v} \times (m\mathbf{v}) + \mathbf{r} \times \mathbf{F}.$$
Como qualquer vetor cruzado com um múltiplo escalar de si mesmo se anula ($\mathbf{v} \times m\mathbf{v} = \mathbf{0}$), a identidade se reduz de forma limpa a $\boldsymbol{\tau} = d\mathbf{L}/dt$.

## Exemplo resolvido

Um disco de massa $m = 2\text{ kg}$ desliza sobre uma mesa horizontal lisa (plano $xy$) e passa por $\mathbf{r} = (4, 3, 0)\text{ m}$ com velocidade $\mathbf{v} = (-2, 5, 0)\text{ m/s}$ enquanto uma força horizontal constante $\mathbf{F} = (1, 6, 0)\text{ N}$ atua sobre ele. Determine $L_z$ e $\tau_z$ em relação à origem.

Calcule $L_z = m(x v_y - y v_x) = 2(4(5) - 3(-2)) = 2(20 + 6) = 52\text{ kg}\cdot\text{m}^2/\text{s}$. Calcule $\tau_z = x F_y - y F_x = 4(6) - 3(1) = 24 - 3 = 21\text{ N}\cdot\text{m}$. Verificação dimensional: $(\text{kg})(\text{m})(\text{m/s}) = \text{kg}\cdot\text{m}^2/\text{s}$, e $dL_z/dt$ tem unidades $\text{kg}\cdot\text{m}^2/\text{s}^2 = \text{N}\cdot\text{m}$.

## Casos limites e validade

Se a partícula se move diretamente em direção a $O$ ou se afastando dele ($r_\perp = 0$), então $\mathbf{L} = \mathbf{0}$. Se $O$ for deslocado para uma nova origem fixa $O'$, tanto $\mathbf{L}$ quanto $\boldsymbol{\tau}$ mudam: $\mathbf{L}' = \mathbf{L} - \mathbf{r}_{O'}\times\mathbf{p}$. A relação $\boldsymbol{\tau} = d\mathbf{L}/dt$ falha se a origem acelerar arbitrariamente, exceto quando a origem está no centro de massa do sistema ou acelera instantaneamente paralela a $\mathbf{r}_{\text{cm}}$.

### Erro comum

Os estudantes frequentemente afirmam que uma partícula que se move em linha reta com velocidade constante tem momento angular nulo. A menos que sua linha de movimento passe diretamente pelo polo escolhido ($b = 0$), seu momento angular em relação a $O$ é não nulo e constante: $|\mathbf{L}| = m b v$.

## Conceitos relacionados

Esta aula se apoia em Segunda lei de Newton e equação do movimento e Vetores: módulo e direção. Ela fundamenta Momento de inércia e teorema dos eixos paralelos, Redução de força central e potencial efetivo, Referenciais girantes e forças fictícias e Álgebra do momento angular orbital.
