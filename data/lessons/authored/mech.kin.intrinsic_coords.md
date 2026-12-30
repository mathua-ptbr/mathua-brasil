# Componentes tangencial e normal da aceleração

Quando uma montanha-russa sobe um looping ou um carro de corrida contorna uma chicane sinuosa, a maneira mais informativa de decompor a aceleração não é ao longo de eixos fixos norte-sul, mas ao longo da própria curva. As coordenadas intrínsecas (de trajetória ou de Frenet-Serret) fixam um vetor unitário tangente móvel diretamente ao longo da direção instantânea do movimento e um vetor normal principal apontando para o centro de curvatura. Essa decomposição separa a aceleração em uma parcela que altera o módulo da velocidade da partícula e uma parcela perpendicular que encurva a trajetória.

## Definição

Seja $s(t)$ o comprimento de arco ($\text{m}$, dimensão $[L]$) medido ao longo de uma curva suave no espaço $\mathbf{r}(s)$ e seja $v(t) = ds/dt > 0$ o módulo da velocidade ($\text{m/s}$). O vetor unitário tangente é $\hat{\mathbf{T}} = \mathbf{v}/v = d\mathbf{r}/ds$. Onde a trajetória se encurva, a curvatura é $\kappa = \|d\hat{\mathbf{T}}/ds\| \ge 0$ ($\text{m}^{-1}$, dimensão $[L]^{-1}$), o raio de curvatura é $\rho = 1/\kappa$ ($\text{m}$, dimensão $[L]$) e o vetor unitário normal principal é $\hat{\mathbf{N}} = (1/\kappa)\,d\hat{\mathbf{T}}/ds$, apontando estritamente para o lado côncavo da curva. A aceleração se decompõe como $\mathbf{a} = a_T\hat{\mathbf{T}} + a_N\hat{\mathbf{N}}$ em $\text{m/s}^2$.

## Aceleração tangencial e variação do módulo da velocidade

A componente tangencial é simplesmente a derivada temporal do módulo escalar da velocidade:
$$a_T = \frac{dv}{dt} = \frac{\mathbf{a}\cdot\mathbf{v}}{v}.$$
$a_T$ positivo significa que a partícula está acelerando ao longo de sua trajetória, $a_T$ negativo significa que está desacelerando e $a_T = 0$ significa que o módulo da velocidade é instantaneamente estacionário (velocidade constante ou um extremo local do módulo da velocidade).

## Aceleração normal e raio de curvatura

A componente normal é sempre não negativa e depende do módulo da velocidade e da curvatura local:
$$a_N = \kappa v^2 = \frac{v^2}{\rho} = \frac{\|\mathbf{v} \times \mathbf{a}\|}{v}.$$
Como $\hat{\mathbf{T}} \perp \hat{\mathbf{N}}$, a aceleração total satisfaz $a^2 = a_T^2 + a_N^2$, o que fornece a fórmula algébrica prática $a_N = \sqrt{\|\mathbf{a}\|^2 - a_T^2}$ sempre que $\mathbf{v}$ e $\mathbf{a}$ são conhecidos em componentes cartesianas.

## Curvatura de trajetórias planas a partir de coordenadas cartesianas

Para uma trajetória plana $y = f(x)$, o raio de curvatura local é
$$\rho = \frac{\left[1 + (y')^2\right]^{3/2}}{|y''|}.$$
Em uma crista ou vale onde $y' = 0$, isso se simplifica diretamente para $\rho = 1/|y''|$, permitindo avaliar imediatamente $a_N = v^2|y''|$ no ápice de uma parábola de projétil ou no topo de uma colina.

## Dedução

Escreva a velocidade como $\mathbf{v}(t) = v(t)\hat{\mathbf{T}}(s(t))$. Derive em relação ao tempo usando a regra do produto e a regra da cadeia $d/dt = (ds/dt)\,d/ds = v\,d/ds$:
$$\mathbf{a} = \frac{d\mathbf{v}}{dt} = \frac{dv}{dt}\hat{\mathbf{T}} + v\frac{d\hat{\mathbf{T}}}{ds}\frac{ds}{dt} = \frac{dv}{dt}\hat{\mathbf{T}} + v^2(\kappa\hat{\mathbf{N}}) = \frac{dv}{dt}\hat{\mathbf{T}} + \frac{v^2}{\rho}\hat{\mathbf{N}}.$$
Tomando o produto escalar com $\hat{\mathbf{T}} = \mathbf{v}/v$ isola-se $a_T = (\mathbf{a}\cdot\mathbf{v})/v$, e tomando o produto vetorial com $\mathbf{v} = v\hat{\mathbf{T}}$ obtém-se $\mathbf{v}\times\mathbf{a} = v a_N (\hat{\mathbf{T}}\times\hat{\mathbf{N}})$, logo $a_N = \|\mathbf{v}\times\mathbf{a}\|/v$.

## Exemplo resolvido

Em certo instante, um drone voa com velocidade cartesiana $\mathbf{v} = (6, 8, 0)\text{ m/s}$ e aceleração $\mathbf{a} = (5, 0, 0)\text{ m/s}^2$. Determine sua aceleração tangencial $a_T$, sua aceleração normal $a_N$ e o raio de curvatura instantâneo $\rho$.

Primeiro calcule o módulo da velocidade: $v = \sqrt{6^2 + 8^2} = \sqrt{100} = 10\text{ m/s}$. Projete $\mathbf{a}$ sobre $\hat{\mathbf{T}}$:
$$a_T = \frac{\mathbf{a}\cdot\mathbf{v}}{v} = \frac{5(6) + 0(8)}{10} = \frac{30}{10} = 3\text{ m/s}^2.$$
Calcule a componente normal a partir de $\|\mathbf{a}\| = 5\text{ m/s}^2$:
$$a_N = \sqrt{a^2 - a_T^2} = \sqrt{5^2 - 3^2} = \sqrt{16} = 4\text{ m/s}^2.$$
Por fim, resolva $a_N = v^2/\rho$ para o raio de curvatura:
$$\rho = \frac{v^2}{a_N} = \frac{10^2}{4} = 25\text{ m}.$$
Verificação dimensional: $(\text{m/s})^2/(\text{m/s}^2) = \text{m}$.

## Casos limites e validade

Em uma reta, $\kappa = 0$ ($\rho \to \infty$), logo $a_N = 0$ e $\mathbf{a} = (dv/dt)\hat{\mathbf{T}}$. Em um círculo de raio constante $R$, $\rho = R$ em toda parte, recuperando $a_N = v^2/R$ e $a_T = R\alpha$. O referencial de Frenet $(\hat{\mathbf{T}}, \hat{\mathbf{N}})$ deixa de ser válido em pontos de inflexão onde $\kappa = 0$ (onde $\hat{\mathbf{N}}$ muda de sentido descontinuamente) e em instantes de repouso $v = 0$, onde $\hat{\mathbf{T}}$ não está definido.

### Erro comum

Os estudantes frequentemente confundem $dv/dt$ (a derivada do módulo escalar da velocidade, que é $a_T$) com $\|d\mathbf{v}/dt\|$ (o módulo do vetor aceleração, $\sqrt{a_T^2 + a_N^2}$). No movimento circular uniforme, $dv/dt = 0$ mesmo que $\|d\mathbf{v}/dt\| = v^2/R > 0$.

## Conceitos relacionados

Esta aula se apoia em Movimento circular uniforme e não uniforme e em Curvatura. Ela reforça a cinemática em coordenadas polares e as restrições de trajetória de corpos rígidos em toda a mecânica clássica.
