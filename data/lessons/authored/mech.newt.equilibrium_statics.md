# Equilíbrio estático de conjuntos rígidos

Pontes, guindastes, escadas apoiadas em paredes e sacadas em balanço devem permanecer completamente imóveis sob a ação da gravidade e de cargas externas. Garantir força resultante nula é necessário para impedir que a estrutura translade, mas uma gangorra com forças iguais para cima e para baixo em extremidades opostas ainda gira descontroladamente. O equilíbrio estático de qualquer conjunto rígido extenso exige duas condições vetoriais simultâneas: força externa resultante nula e torque externo resultante nulo em relação a qualquer pivô de referência.

## Definição

Para um conjunto rígido em repouso em um referencial inercial, sejam forças externas $\mathbf{F}_i$ ($\text{N}$) aplicadas em pontos de aplicação $\mathbf{r}_i$ ($\text{m}$) em relação a um pivô de referência escolhido $O$. O torque da força $\mathbf{F}_i$ em relação a $O$ é $\boldsymbol{\tau}_i = \mathbf{r}_i \times \mathbf{F}_i$, com dimensão $[M][L]^2[T]^{-2}$ e unidade SI newton-metro ($\text{N}\cdot\text{m}$). Na estática plana no plano $xy$, torques no sentido anti-horário em relação ao eixo $z$ são positivos e torques no sentido horário são negativos, com magnitude escalar $\tau = r_\perp F = r F\sin\phi$. O equilíbrio estático vale se e somente se
$$\sum_{i} \mathbf{F}_i = \mathbf{0}, \qquad \sum_{i} \boldsymbol{\tau}_i = \mathbf{0}.$$

## Equilíbrio de forças e torques em vigas horizontais

Uma viga horizontal uniforme de massa $m_b$ e comprimento $L$ apoiada em dois pilares em suas extremidades (ou em pontos deslocados) com cargas pontuais adicionais $m_k g$ é resolvida de forma limpa tomando torques em relação a um dos apoios como pivô. Escolher o pivô diretamente sobre uma força de reação desconhecida dá a essa força braço de alavanca nulo ($r_\perp = 0$), desacoplando as equações de modo que a segunda força de reação é encontrada em uma linha e o equilíbrio vertical de forças $\sum F_y = 0$ fornece imediatamente a primeira reação.

## Independência do pivô e estabilidade de balanços

Se $\sum \mathbf{F}_i = \mathbf{0}$ e $\sum \boldsymbol{\tau}_i = \mathbf{0}$ em relação a um pivô $O$, então o torque resultante também se anula em relação a qualquer outro ponto $O'$ do espaço. Quando uma viga se projeta além de um fulcro, o tombamento começa precisamente no limiar em que a força normal do tirante traseiro ou do segundo apoio cai a zero ($N_1 = 0$), deixando toda a carga sustentada no fulcro.

## Escadas apoiadas e hastes articuladas

Para uma escada uniforme de massa $m$ e comprimento $L$ apoiada em um piso rugoso formando ângulo $\theta$ com uma parede vertical sem atrito, três equações escalares governam o equilíbrio: equilíbrio horizontal ($f_s = N_w$), equilíbrio vertical ($N_f = mg$) e equilíbrio de torques em relação à base ($N_w L\sin\theta = mg(L/2)\cos\theta$). Resolvendo, obtém-se o atrito necessário no piso $f_s = \frac{1}{2}mg\cot\theta$ e o coeficiente mínimo de segurança $\mu_{s,\min} = \frac{1}{2}\cot\theta$.

## Dedução

Seja um corpo rígido satisfazendo $\sum_i \mathbf{F}_i = \mathbf{0}$ e $\sum_i (\mathbf{r}_i - \mathbf{r}_O) \times \mathbf{F}_i = \mathbf{0}$ em relação a um ponto escolhido $\mathbf{r}_O$. Calcule o torque total em relação a qualquer outro ponto $\mathbf{r}_{O'}$:
$$\sum_i (\mathbf{r}_i - \mathbf{r}_{O'}) \times \mathbf{F}_i = \sum_i [(\mathbf{r}_i - \mathbf{r}_O) + (\mathbf{r}_O - \mathbf{r}_{O'})] \times \mathbf{F}_i = \sum_i (\mathbf{r}_i - \mathbf{r}_O)\times\mathbf{F}_i + (\mathbf{r}_O - \mathbf{r}_{O'}) \times \sum_i \mathbf{F}_i.$$
O primeiro termo é zero por hipótese e o segundo se anula porque $\sum_i \mathbf{F}_i = \mathbf{0}$. Portanto, o equilíbrio é estritamente independente da escolha do pivô, permitindo escolher o pivô que elimina o maior número de incógnitas.

## Exemplo resolvido

Uma viga uniforme horizontal de passarela tem comprimento $L = 8\text{ m}$ e massa $m_b = 40\text{ kg}$ e repousa sobre dois apoios: apoio $A$ em $x = 0$ e apoio $B$ em $x = 8\text{ m}$. Um caminhante de massa $m_h = 60\text{ kg}$ está em $x = 2\text{ m}$ a partir do apoio $A$ ($g = 10\text{ m/s}^2$). Encontre as forças normais para cima $N_A$ e $N_B$.

O peso da viga $W_b = 400\text{ N}$ atua em seu ponto médio $x = 4\text{ m}$, e o peso do caminhante $W_h = 600\text{ N}$ atua em $x = 2\text{ m}$. Tome torques no sentido anti-horário como positivos em relação ao pivô $A$ ($x = 0$):
$$N_B(8\text{ m}) - (400\text{ N})(4\text{ m}) - (600\text{ N})(2\text{ m}) = 0 \implies 8 N_B = 1600 + 1200 = 2800\text{ N}\cdot\text{m}.$$
Assim, $N_B = 2800 / 8 = 350\text{ N}$. O equilíbrio vertical de forças dá $N_A + N_B = 400 + 600 = 1000\text{ N}$, logo $N_A = 650\text{ N}$. Verificação cruzada dos torques em relação ao pivô $B$: $(400)(4) + (600)(6) - 650(8) = 1600 + 3600 - 5200 = 0$. Verificação dimensional: $(\text{N}\cdot\text{m})/\text{m} = \text{N}$.

## Casos limites e validade

Se o caminhante se mover para o ponto médio $x = 4\text{ m}$, a simetria dá $N_A = N_B = 500\text{ N}$. Se o caminhante ficar diretamente sobre o apoio $A$ ($x = 0$), $N_B = 200\text{ N}$ (metade do peso da viga) e $N_A = 800\text{ N}$. Quando uma estrutura tem mais componentes de reação desconhecidos do que equações de equilíbrio independentes (como uma viga sobre três apoios rígidos), ela é estaticamente indeterminada: a estática do corpo rígido sozinha não consegue determinar as reações individuais sem modelar a deformação elástica.

### Erro comum

Os estudantes frequentemente esquecem de incluir o peso da própria viga atuando em seu centro de massa, ou multiplicam a força pelo comprimento total da haste em vez do braço de alavanca perpendicular $r\sin\phi$. Sempre liste o peso da viga explicitamente no diagrama de corpo livre e verifique que o torque em relação a um segundo pivô também soma zero.

## Conceitos relacionados

Esta aula se baseia em Diagramas de corpo livre e decomposição de forças e em Forças internas e dinâmica de muitos corpos. Ela prepara para Torque e momento angular de uma partícula e Momento de inércia e teorema dos eixos paralelos.
