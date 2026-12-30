# Segunda lei de Newton e equação do movimento

A segunda lei de Newton é o motor dinâmico central da mecânica clássica: ela converte interações físicas — gravidade, molas, tração, atrito e campos — em uma equação diferencial de segunda ordem que prevê a trajetória futura de uma partícula a partir de sua posição e velocidade iniciais. Em um referencial inercial, a força externa resultante é igual à taxa de variação temporal do momento linear, reduzindo-se a $\mathbf{F}_{\text{net}} = m\mathbf{a}$ para qualquer corpo de massa constante. Conhecer a lei de força permite resolver diretamente para a aceleração ou, inversamente, inferir forças desconhecidas a partir do movimento observado.

## Definição

Em um referencial inercial, considere uma partícula com massa inercial constante $m > 0$ ($\text{kg}$, dimensão $[M]$), velocidade $\mathbf{v}(t)$ ($\text{m/s}$), momento linear $\mathbf{p} = m\mathbf{v}$ ($\text{kg}\cdot\text{m/s}$, dimensão $[M][L][T]^{-1}$) e força externa resultante $\mathbf{F}_{\text{net}} = \sum_i \mathbf{F}_i$ ($\text{N} = \text{kg}\cdot\text{m/s}^2$, dimensão $[M][L][T]^{-2}$). A segunda lei de Newton afirma que
$$\mathbf{F}_{\text{net}} = \frac{d\mathbf{p}}{dt} = m\frac{d^2\mathbf{r}}{dt^2} = m\mathbf{a}.$$
Em coordenadas cartesianas, isso se divide em três equações escalares: $F_x = m\ddot{x}$, $F_y = m\ddot{y}$ e $F_z = m\ddot{z}$, com força positiva produzindo aceleração positiva ao longo de cada eixo.

## Superposição vetorial e equações por componentes

As forças se somam como vetores antes de dividir pela massa: $\mathbf{a} = (\sum_i \mathbf{F}_i)/m$. Duas forças atuando ao longo de eixos ortogonais produzem acelerações independentes ao longo desses eixos, e o módulo da aceleração é $a = \sqrt{F_x^2 + F_y^2 + F_z^2}/m$. Dobrar a massa sob uma força resultante fixa reduz a aceleração à metade, enquanto dobrar a força resultante sobre uma massa fixa dobra a aceleração.

## Integrando forças constantes e dependentes do tempo

Quando $\mathbf{F}(t)$ depende apenas do tempo, a segunda lei de Newton se integra diretamente pelo cálculo:
$$\mathbf{v}(t) = \mathbf{v}_0 + \frac{1}{m}\int_0^t \mathbf{F}(t')\,dt', \qquad \mathbf{r}(t) = \mathbf{r}_0 + \int_0^t \mathbf{v}(t')\,dt'.$$
Para uma força constante, isso recupera imediatamente a cinemática de aceleração constante com $\mathbf{a} = \mathbf{F}/m$. Para uma força que cresce linearmente $F(t) = c t$, a velocidade cresce quadraticamente como $v_0 + c t^2/(2m)$ e o deslocamento cresce cubicamente como $v_0 t + c t^3/(6m)$.

## Peso aparente e referenciais acelerados

Quando uma pessoa de massa $m$ está sobre uma balança dentro de um elevador que acelera verticalmente com $a_y$ (positivo para cima), a segunda lei de Newton ao longo de $+y$ fornece $N - mg = m a_y$, de modo que a força normal (peso aparente) é
$$N = m(g + a_y).$$
Aceleração para cima aumenta o peso aparente acima de $mg$, aceleração para baixo o reduz e a queda livre ($a_y = -g$) leva a $N = 0$.

## Dedução

Partindo da formulação do momento $\mathbf{F}_{\text{net}} = d\mathbf{p}/dt$ com $\mathbf{p} = m\mathbf{v}$, aplique a regra do produto:
$$\mathbf{F}_{\text{net}} = m\frac{d\mathbf{v}}{dt} + \mathbf{v}\frac{dm}{dt}.$$
Para qualquer partícula de massa fixa ou corpo rígido fechado, $dm/dt = 0$, resultando em $\mathbf{F}_{\text{net}} = m\mathbf{a}$. Dada uma lei de força unidimensional separável $F(v)$ ou $F(t)$, a separação de variáveis fornece $m\,dv = F(t)\,dt$ ou $m\,dv/F(v) = dt$, que se integra de forma única uma vez especificados os dados iniciais $(x_0, v_0)$.

## Exemplo resolvido

Um trenó de laboratório de massa $m = 6\text{ kg}$ parte do repouso em $x = 0$ sobre um trilho horizontal sem atrito ($+x$ para a direita). Um atuador motorizado aplica uma força horizontal variável no tempo $F_x(t) = 12t$ (em newtons, com $t$ em segundos, de modo que a inclinação é $12\text{ N/s}$). Determine a aceleração, a velocidade e o deslocamento do trenó em $t = 3\text{ s}$.

Pela segunda lei de Newton, $a_x(t) = F_x(t)/m = (12t)/6 = 2t\text{ m/s}^2$. Em $t = 3\text{ s}$, $a_x(3) = 6\text{ m/s}^2$. Integre a aceleração de 0 a $t$ com $v_0 = 0$:
$$v_x(t) = \int_0^t 2t'\,dt' = t^2 \implies v_x(3) = 9\text{ m/s}.$$
Integre a velocidade de 0 a $t$ com $x_0 = 0$:
$$x(t) = \int_0^t (t')^2\,dt' = \frac{t^3}{3} \implies x(3) = \frac{27}{3} = 9\text{ m}.$$
Verificação dimensional: $(12\text{ N/s})/(6\text{ kg}) = 2\text{ m/s}^3$, de modo que multiplicar por $t^3$ resulta em metros.

## Casos limites e validade

Quando $\mathbf{F}_{\text{net}} = \mathbf{0}$, $\mathbf{a} = \mathbf{0}$ e a primeira lei de Newton é recuperada dentro do referencial inercial. Para um foguete perdendo massa ($dm/dt \neq 0$), escrever cegamente $F = m\,dv/dt + v\,dm/dt$ é inválido porque viola a invariância galileana; é preciso contabilizar explicitamente o momento dos gases expelidos por meio da equação do foguete de Tsiolkovsky. A velocidades próximas de $c$, o momento newtoniano $m\mathbf{v}$ deve ser substituído pelo momento relativístico $\gamma m\mathbf{v}$.

### Erro comum

Os estudantes frequentemente aplicam $x = \frac{1}{2}a(t)t^2$ a uma força variável no tempo, substituindo a aceleração final $a(3) = 6\text{ m/s}^2$ em $\frac{1}{2}(6)(3)^2 = 27\text{ m}$ em vez de integrar para obter $9\text{ m}$. As fórmulas de aceleração constante falham sempre que a força depende do tempo, da posição ou da velocidade.

## Conceitos relacionados

Esta aula se baseia em Inércia e primeira lei de Newton, Aceleração e cinemática de aceleração constante e Equações diferenciais separáveis. Ela ancora Pares ação-reação e terceira lei de Newton, Diagramas de corpo livre e decomposição de forças, Arrasto de fluido linear e quadrático, Trabalho mecânico e teorema do trabalho-energia e Torque e momento angular de uma partícula.
