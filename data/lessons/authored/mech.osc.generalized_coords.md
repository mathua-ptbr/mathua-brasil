# Coordenadas generalizadas e trabalho virtual

A segunda lei de Newton obriga você a acompanhar forças de tração e normais desconhecidas ao longo de cada fio, dobradiça e contato de rolamento, mesmo quando você nunca quer conhecê-las. A mecânica analítica contorna completamente as forças de vínculo ao escolher coordenadas generalizadas independentes $q_1, \dots, q_n$ que satisfazem automaticamente todos os vínculos holonômicos, e então projeta as forças ativas por meio do princípio dos trabalhos virtuais de d'Alembert — no qual as forças de vínculo ideais se anulam identicamente porque atuam perpendicularmente a todo deslocamento virtual permitido.

## Definição

Para um sistema com $n = dN - m$ graus de liberdade, as coordenadas generalizadas $q_1, \dots, q_n$ especificam de forma única a posição de cada partícula $\mathbf{r}_\alpha = \mathbf{r}_\alpha(q_1, \dots, q_n, t)$ (as coordenadas não precisam ter unidades de comprimento: ângulos são adimensionais, áreas têm $[L]^2$). Um deslocamento virtual $\delta\mathbf{r}_\alpha = \sum_{j=1}^n \frac{\partial\mathbf{r}_\alpha}{\partial q_j}\delta q_j$ é uma variação infinitesimal de configuração compatível com os vínculos em tempo congelado ($\delta t = 0$). O trabalho virtual das forças ativas é $\delta W = \sum_\alpha \mathbf{F}_\alpha\cdot\delta\mathbf{r}_\alpha = \sum_{j=1}^n Q_j\delta q_j$, o que define a força generalizada
$$Q_j = \sum_{\alpha=1}^{N} \mathbf{F}_\alpha \cdot \frac{\partial\mathbf{r}_\alpha}{\partial q_j}.$$

## Coordenadas generalizadas independentes e mapeamento de velocidades

Derivando $\mathbf{r}_\alpha(q, t)$ pela regra da cadeia, expressa-se a velocidade de cada partícula em termos das velocidades generalizadas $\dot{q}_j$:
$$\mathbf{v}_\alpha = \sum_{j=1}^{n} \frac{\partial\mathbf{r}_\alpha}{\partial q_j}\dot{q}_j + \frac{\partial\mathbf{r}_\alpha}{\partial t}.$$
Por exemplo, um pêndulo duplo plano usa apenas dois ângulos $(\theta_1, \theta_2)$ em vez de quatro coordenadas cartesianas $(x_1, y_1, x_2, y_2)$ e duas trações nas hastes.

## Forças generalizadas e compatibilidade dimensional

Como $Q_j\delta q_j$ sempre tem unidades de energia ($\text{J}$), a unidade SI de $Q_j$ depende de $q_j$: se $q_j$ é um comprimento ($\text{m}$), $Q_j$ é uma força ($\text{N}$); se $q_j$ é um ângulo (rad), $Q_j$ é um torque ($\text{N}\cdot\text{m}$). Para forças conservativas provenientes de $U(q_1, \dots, q_n)$, tem-se automaticamente $Q_j = -\partial U/\partial q_j$.

## Princípio dos trabalhos virtuais para o equilíbrio estático

Para qualquer sistema com vínculos ideais (sem atrito, rígidos) em equilíbrio estático, as forças de vínculo realizam trabalho virtual nulo ($\sum_\alpha \mathbf{R}_\alpha\cdot\delta\mathbf{r}_\alpha = 0$), de modo que o equilíbrio vale se e somente se $\delta W = 0$ para todo $\delta q_j$ independente — equivalentemente, $Q_j = 0$ para todo $j = 1, \dots, n$.

## Dedução

No equilíbrio estático, a força total sobre cada partícula se anula: $\mathbf{F}_\alpha^{\text{act}} + \mathbf{R}_\alpha = \mathbf{0}$. Tomando o produto escalar com qualquer deslocamento virtual $\delta\mathbf{r}_\alpha$ compatível com os vínculos e somando sobre $\alpha$, obtém-se
$$\sum_\alpha \mathbf{F}_\alpha^{\text{act}}\cdot\delta\mathbf{r}_\alpha + \sum_\alpha \mathbf{R}_\alpha\cdot\delta\mathbf{r}_\alpha = 0.$$
Vínculos ideais (trilhos lisos, cordas inextensíveis esticadas, rolamento sem escorregamento) satisfazem $\sum_\alpha \mathbf{R}_\alpha\cdot\delta\mathbf{r}_\alpha = 0$. Substituindo $\delta\mathbf{r}_\alpha = \sum_j (\partial\mathbf{r}_\alpha/\partial q_j)\delta q_j$, obtém-se $\sum_{j=1}^n Q_j\delta q_j = 0$. Como os $\delta q_j$ são independentes, cada $Q_j$ deve se anular separadamente.

## Exemplo resolvido

Dois blocos de massa $m_1 = 5\text{ kg}$ (sobre uma rampa lisa com $\sin\theta = 3/5$) e $m_2$ (pendurado verticalmente) estão unidos por um fio esticado que passa por uma polia ($g = 10\text{ m/s}^2$). Use a única coordenada generalizada $s$ (distância que $m_1$ sobe pela rampa) e o trabalho virtual para encontrar a massa de equilíbrio $m_2$, e calcule também a força generalizada $Q_\theta$ sobre um pêndulo de massa $m = 3\text{ kg}$, comprimento $\ell = 2\text{ m}$ com $\sin\theta = 1/2$.

Para o par rampa-polia, um deslocamento virtual $\delta s$ eleva $m_1$ em $\delta y_1 = \delta s\sin\theta$ e abaixa $m_2$ em $\delta y_2 = -\delta s$. O trabalho virtual é $\delta W = (-m_1 g\sin\theta + m_2 g)\delta s = 0$, o que dá $m_2 = m_1\sin\theta = 5(3/5) = 3\text{ kg}$ sem nunca resolver para a tração no fio! Para o pêndulo, $U(\theta) = -mg\ell\cos\theta$, logo
$$Q_\theta = -\frac{\partial U}{\partial\theta} = -mg\ell\sin\theta = -(3)(10)(2)(1/2) = -30\text{ N}\cdot\text{m}.$$
Verificação dimensional: $Q_\theta\delta\theta$ tem unidades $(\text{N}\cdot\text{m})(1) = \text{J}$.

## Casos limites e validade

Quando $q_1 = x, q_2 = y, q_3 = z$ (coordenadas cartesianas sem vínculos), $Q_x = F_x, Q_y = F_y, Q_z = F_z$. O trabalho virtual despreza o atrito de deslizamento apenas quando o vínculo é ideal; se houver atrito cinético atuando ao longo de um trilho-guia, o atrito realiza trabalho virtual não nulo e deve ser incluído dentro da força generalizada ativa $Q_j$.

### Erro comum

Os estudantes frequentemente confundem um deslocamento virtual $\delta\mathbf{r}$ com o deslocamento real $d\mathbf{r} = \mathbf{v}\,dt$ quando um vínculo se move no tempo (como o piso de um elevador que sobe). A força normal real realiza trabalho ao longo de $d\mathbf{r}$, enquanto o deslocamento virtual congela o tempo ($\delta t = 0$), mantendo $\mathbf{R}\cdot\delta\mathbf{r} = 0$.

## Conceitos relacionados

Esta aula se apoia em Vínculos cinemáticos e graus de liberdade e em Trabalho mecânico e o teorema do trabalho-energia. Ela leva diretamente à mecânica lagrangiana para sistemas físicos.
