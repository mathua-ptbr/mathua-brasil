# Forças internas e dinâmica de muitos corpos

Quando um artefato pirotécnico explode em pleno voo, dezenas de fragmentos em chamas se espalham violentamente em todas as direções, impulsionados por forças químicas intensas dentro do invólucro. No entanto, se você acompanhar a posição média ponderada pela massa de todos os fragmentos (ignorando a resistência do ar), esse centro de massa continua suavemente ao longo da mesma parábola original, como se nenhuma explosão tivesse ocorrido. A terceira lei de Newton garante que toda força interna de cada par se cancela identicamente quando somada sobre o sistema, de modo que apenas as forças externas resultantes podem acelerar o centro de massa.

## Definição

Considere um sistema de $N$ partículas com massas $m_i > 0$ ($\text{kg}$), massa total $M = \sum_{i=1}^N m_i$, posições $\mathbf{r}_i$ ($\text{m}$) e velocidades $\mathbf{v}_i$ ($\text{m/s}$). Sobre a partícula $i$, a força total se divide em uma força externa $\mathbf{F}_i^{\text{ext}}$ proveniente de agentes fora do sistema, mais as forças internas $\sum_{j \neq i} \mathbf{F}_{ji}$ exercidas pelas outras partículas dentro do sistema (todas em newtons $\text{N}$). O momento linear total é $\mathbf{P} = \sum_{i=1}^N m_i \mathbf{v}_i = M\mathbf{V}_{\text{cm}}$ ($\text{kg}\cdot\text{m/s}$) e a aceleração do centro de massa é $\mathbf{A}_{\text{cm}} = d^2\mathbf{R}_{\text{cm}}/dt^2$ ($\text{m/s}^2$).

## Equação de movimento do centro de massa

Somando a segunda lei de Newton sobre todas as $N$ partículas, elimina-se cada par de forças internas e obtém-se
$$\mathbf{F}_{\text{ext}} = \sum_{i=1}^{N} \mathbf{F}_i^{\text{ext}} = M\mathbf{A}_{\text{cm}} = \frac{d\mathbf{P}}{dt}.$$
Por mais complexas que sejam as molas internas, as colisões ou as explosões, o centro de massa se move exatamente como uma única partícula de massa $M$ sujeita a $\mathbf{F}_{\text{ext}}$.

## Fragmentação e rastreamento da trajetória do ponto médio

Se um projétil de massa $M$ se rompe no ar apenas sob forças explosivas internas em dois pedaços $m_1$ e $m_2$, o centro de massa ainda atinge o alcance $R_{\text{cm}}$ que teria sem a explosão. Sabendo onde $m_1$ cai, em $x_1$, determina-se imediatamente onde $m_2$ deve cair:
$$m_1 x_1 + m_2 x_2 = (m_1 + m_2)R_{\text{cm}} \implies x_2 = \frac{(m_1 + m_2)R_{\text{cm}} - m_1 x_1}{m_2}.$$

## Decomposição da energia cinética de Koenig

Decompondo a velocidade de cada partícula em relação ao centro de massa como $\mathbf{v}_i = \mathbf{V}_{\text{cm}} + \mathbf{u}_i$ (onde $\sum m_i \mathbf{u}_i = \mathbf{0}$), separa-se a energia cinética total de forma limpa em energia de translação do conjunto mais energia cinética interna relativa:
$$K_{\text{tot}} = \frac{1}{2}M V_{\text{cm}}^2 + \frac{1}{2}\sum_{i=1}^{N} m_i u_i^2 = K_{\text{cm}} + K_{\text{rel}}.$$
As forças internas não podem alterar $K_{\text{cm}}$, embora possam converter energia química ou elástica armazenada em $K_{\text{rel}}$ (explosões) ou dissipar $K_{\text{rel}}$ em calor (colisões inelásticas).

## Dedução

Escreva a segunda lei de Newton para a partícula $i$: $m_i\ddot{\mathbf{r}}_i = \mathbf{F}_i^{\text{ext}} + \sum_{j \neq i}\mathbf{F}_{ji}$. Some sobre $i = 1, \dots, N$:
$$\sum_{i=1}^{N} m_i \ddot{\mathbf{r}}_i = \sum_{i=1}^{N} \mathbf{F}_i^{\text{ext}} + \sum_{i=1}^{N}\sum_{j \neq i} \mathbf{F}_{ji}.$$
Agrupe cada par não ordenado $\{i, j\}$ na soma dupla como $(\mathbf{F}_{ji} + \mathbf{F}_{ij})$. Pela terceira lei de Newton, $\mathbf{F}_{ji} + \mathbf{F}_{ij} = \mathbf{0}$ para todo par, de modo que toda a soma dupla interna se anula identicamente. Como $\sum m_i \ddot{\mathbf{r}}_i = M\ddot{\mathbf{R}}_{\text{cm}}$, obtemos $\mathbf{F}_{\text{ext}} = M\mathbf{A}_{\text{cm}}$. Para a energia cinética, expandindo $\frac{1}{2}\sum m_i\|\mathbf{V}_{\text{cm}} + \mathbf{u}_i\|^2$ obtém-se $\frac{1}{2}M V_{\text{cm}}^2 + \mathbf{V}_{\text{cm}}\cdot(\sum m_i \mathbf{u}_i) + \frac{1}{2}\sum m_i u_i^2$, e o termo cruzado se anula porque $\sum m_i \mathbf{u}_i = \mathbf{0}$.

## Exemplo resolvido

Um projétil de teste de massa $M = 10\text{ kg}$ é lançado sobre solo plano em uma trajetória cujo ponto de queda, se intacto, seria $R_{\text{cm}} = 120\text{ m}$. No ápice, uma carga interna divide o projétil em um pedaço de $m_1 = 4\text{ kg}$ que cai verticalmente e atinge o solo em $x_1 = 60\text{ m}$, e um pedaço de $m_2 = 6\text{ kg}$. Determine a posição de queda $x_2$ do segundo pedaço.

A gravidade é a única força externa antes do impacto, então o centro de massa ainda atinge $X_{\text{cm}} = 120\text{ m}$ no momento em que ambos os fragmentos tocam o solo (eles foram lançados horizontalmente da mesma altura do ápice, portanto têm o mesmo tempo de queda). Aplique a identidade do centro de massa:
$$4(60) + 6 x_2 = 10(120) \implies 240 + 6 x_2 = 1200 \implies 6 x_2 = 960 \implies x_2 = 160\text{ m}.$$
Verificação dimensional: $(\text{kg}\cdot\text{m})/\text{kg} = \text{m}$.

## Casos limites e validade

Quando $\mathbf{F}_{\text{ext}} = \mathbf{0}$, tem-se $\mathbf{A}_{\text{cm}} = \mathbf{0}$ e o momento linear total $\mathbf{P}$ se conserva. Para uma única partícula ($N = 1$), $\mathbf{u}_1 = \mathbf{0}$, $K_{\text{rel}} = 0$ e as equações do sistema se reduzem a $\mathbf{F} = m\mathbf{a}$. No exemplo da fragmentação do projétil, a relação simples de queda $m_1 x_1 + m_2 x_2 = M R_{\text{cm}}$ vale apenas enquanto ambos os fragmentos permanecem no ar sob a mesma gravidade externa; assim que um fragmento toca o solo, um impulso normal externo da Terra atua sobre ele e desloca $\mathbf{A}_{\text{cm}}$.

### Erro comum

Estudantes frequentemente afirmam que forças internas não podem alterar a energia cinética de um sistema. As forças internas não podem alterar o momento linear total $\mathbf{P}$ nem $K_{\text{cm}}$, mas uma explosão interna ou uma mola liberada prontamente aumenta $K_{\text{rel}}$ (e, portanto, $K_{\text{tot}}$) mantendo $\mathbf{P}$ estritamente fixo.

## Conceitos relacionados

Esta aula se baseia em Centro de massa de sistemas de partículas. Ela dá suporte direto a Momento linear e impulso e a Equilíbrio estático de conjuntos rígidos.
