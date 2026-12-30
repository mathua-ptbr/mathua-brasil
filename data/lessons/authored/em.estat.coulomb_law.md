# Lei de Coulomb e superposição de cargas puntiformes

Cargas elétricas estacionárias exercem forças de longo alcance umas sobre as outras através do espaço vazio, sem contato físico. A lei de Coulomb quantifica essa interação entre pares como uma força central de quadrado inverso dirigida ao longo da reta que une as duas cargas, atrativa para sinais opostos e repulsiva para sinais iguais. Como as equações de Maxwell são lineares nos campos eletromagnéticos, a força total sobre qualquer carga de prova em um conjunto com múltiplas cargas é igual à soma vetorial das forças independentes entre pares. Essa descrição eletrostática vale sempre que todas as cargas fontes permanecem em repouso no referencial inercial escolhido e as separações excedem escalas de comprimento nucleares.

## Módulo da força entre duas cargas puntiformes

Duas cargas puntiformes $q_1$ e $q_2$ separadas por uma distância centro a centro $r > 0$ no vácuo interagem com módulo de força
$$F = k_e \frac{|q_1 q_2|}{r^2}, \qquad k_e = \frac{1}{4\pi\varepsilon_0} \approx 8,988 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2,$$
onde $\varepsilon_0 \approx 8,854 \times 10^{-12}\text{ C}^2/(\text{N}\cdot\text{m}^2)$ é a permissividade do vácuo. Dobrar a separação reduz a força por um fator de quatro, enquanto dobrar qualquer uma das cargas dobra a força.

## Superposição colinear e força resultante

Quando as cargas estão ao longo de um único eixo coordenado, como o eixo $x$, cada força entre pares se reduz a uma componente escalar com sinal $F_x$. Fixando $+x$ para a direita, uma carga $q_i$ em $x_i$ empurra uma carga de prova $q_0$ em $x_0$ com componente
$$F_{0i,x} = k_e \frac{q_0 q_i}{(x_0 - x_i)^2}\,\operatorname{sgn}(x_0 - x_i).$$
Somando sobre $i$ obtém-se diretamente a força resultante. Um ponto de equilíbrio onde $F_{\text{net},x} = 0$ ocorre onde contribuições concorrentes de quadrado inverso se cancelam em módulo e apontam em sentidos opostos.

## Superposição vetorial bidimensional

Para cargas distribuídas em um plano, decomponha cada vetor entre pares $\mathbf{F}_{0i}$ em componentes cartesianas ortogonais $(F_{0i,x}, F_{0i,y})$ usando o vetor unitário $\hat{\mathbf{r}}_{0i} = (\mathbf{r}_0 - \mathbf{r}_i)/|\mathbf{r}_0 - \mathbf{r}_i|$. Some as componentes $x$ separadamente das componentes $y$ e, em seguida, reconstrua o módulo resultante $F_{\text{net}} = \sqrt{F_x^2 + F_y^2}$ e o ângulo de direção $\theta = \operatorname{atan2}(F_y, F_x)$.

## Definição

A força eletrostática exercida pela carga puntiforme $q_1$ na posição $\mathbf{r}_1$ sobre a carga puntiforme $q_2$ na posição $\mathbf{r}_2$ no vácuo é
$$\mathbf{F}_{12} = \frac{1}{4\pi\varepsilon_0}\frac{q_1 q_2}{|\mathbf{r}_2 - \mathbf{r}_1|^2}\,\hat{\mathbf{r}}_{12}, \qquad \hat{\mathbf{r}}_{12} = \frac{\mathbf{r}_2 - \mathbf{r}_1}{|\mathbf{r}_2 - \mathbf{r}_1|}.$$
A carga $q$ tem unidade SI coulomb ($\text{C}$, dimensão $\text{I}\cdot\text{T}$), a separação $r$ tem unidade metro ($\text{m}$, dimensão $\text{L}$) e a força $\mathbf{F}$ tem unidade newton ($\text{N} = \text{kg}\cdot\text{m}/\text{s}^2$, dimensão $\text{M}\cdot\text{L}\cdot\text{T}^{-2}$). A convenção de sinais define $\hat{\mathbf{r}}_{12}$ apontando da fonte $q_1$ para o alvo $q_2$, de modo que $q_1 q_2 > 0$ produz repulsão ao longo de $+\hat{\mathbf{r}}_{12}$ e $q_1 q_2 < 0$ produz atração ao longo de $-\hat{\mathbf{r}}_{12}$.

## Dedução

Considere uma carga puntiforme $q_1$ na origem em um espaço tridimensional isotrópico e homogêneo onde as linhas de campo não terminam nem se originam fora das cargas. Por simetria de rotação, a força radial sobre uma carga de prova $q_2$ depende apenas da distância $r$; conservar o fluxo através de esferas concêntricas de área $4\pi r^2$ exige que a intensidade da interação escale como $1/(4\pi r^2)$. A proporcionalidade tanto a $q_1$ quanto a $q_2$ decorre da aditividade da carga em um ponto e da terceira lei de Newton $\mathbf{F}_{12} = -\mathbf{F}_{21}$. Introduzindo o fator de escala do vácuo $1/\varepsilon_0$, obtém-se $\mathbf{F}_{12} = q_1 q_2 \hat{\mathbf{r}}_{12}/(4\pi\varepsilon_0 r^2)$; a linearidade da equação de campo eletrostático subjacente garante $\mathbf{F}_{\text{net}} = \sum_i \mathbf{F}_{i0}$.

## Exemplo resolvido

Coloque $q_0 = +2\,\mu\text{C}$ na origem, $q_1 = +4\,\mu\text{C}$ em $(-0,20\text{ m}, 0)$ e $q_2 = +3\,\mu\text{C}$ em $(0, -0,30\text{ m})$. Tome $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$.

1. A força de $q_1$ sobre $q_0$ empurra no sentido $+x$:
$$F_x = (9 \times 10^9)\frac{(4 \times 10^{-6})(2 \times 10^{-6})}{(0,20)^2} = \frac{72 \times 10^{-3}}{0,04} = 1,80\text{ N}.$$
2. A força de $q_2$ sobre $q_0$ empurra no sentido $+y$:
$$F_y = (9 \times 10^9)\frac{(3 \times 10^{-6})(2 \times 10^{-6})}{(0,30)^2} = \frac{54 \times 10^{-3}}{0,09} = 0,60\text{ N}.$$
3. Módulo resultante:
$$F_{\text{net}} = \sqrt{1,80^2 + 0,60^2} = \sqrt{3,24 + 0,36} = \sqrt{3,60} \approx 1,90\text{ N}.$$
Verificação de unidades: $(\text{N}\cdot\text{m}^2/\text{C}^2)\cdot\text{C}^2/\text{m}^2 = \text{N}$.

## Casos limites e validade

- **Limite de campo distante ($r \to \infty$):** Qualquer distribuição localizada com carga líquida não nula $Q_{\text{tot}}$ se comporta como uma única carga puntiforme com $F \propto Q_{\text{tot}} q_0 / r^2$; se $Q_{\text{tot}} = 0$, a força dominante decai mais rapidamente (como $1/r^3$ ou $1/r^4$).
- **Fronteira quase estática:** Quando as cargas se movem a velocidades $v$ comparáveis a $c$ ou aceleram rapidamente, forças magnéticas e o atraso finito de propagação modificam a interação; a lei de Coulomb é estritamente exata apenas no limite estático $v/c \to 0$.

### Erro comum

Somar diretamente os módulos $F_1 + F_2$ para cargas não colineares em vez de somar as componentes vetoriais. Mesmo em uma dimensão, desprezar o sinal de direção de $\hat{\mathbf{r}}_{12}$ e inserir cargas negativas cruas em $k_e q_1 q_2 / r^2$ sem verificar de que lado a fonte se encontra frequentemente inverte o sinal de uma componente da força.

## Conceitos relacionados

Esta aula se apoia na segunda lei de Newton e equação do movimento e em Adição de vetores e multiplicação por escalar. Ela fornece a base para Campo elétrico e linhas de campo.
