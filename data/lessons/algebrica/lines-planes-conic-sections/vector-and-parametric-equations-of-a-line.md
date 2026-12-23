> Conteúdo adaptado de [Algebrica](https://algebrica.org/vector-and-parametric-equations-of-a-line/), CC BY-NC 4.0

## Da forma cartesiana à forma vetorial

Vimos que a equação de uma reta pode ser escrita na [forma cartesiana](<../lines>), como na equação explícita: \[y = mx + q \]

em que a reta é descrita usando coordenadas no plano. No entanto, as retas também podem ser expressas na **forma vetorial**, usando pontos e [vetores](<../vectors/>) diretores para representar sua posição e orientação.


Consideremos um vetor diretor \( \vec{v} \). A reta que passa por um ponto \( P_0 \) e é paralela a \( \vec{v} \) é formada por todos os pontos \(P\) tais que o vetor \(P - P_0 \) é paralelo a \( \vec{v} \). A **equação vetorial** de uma reta é dada por:

\[P - P_0 = t \vec{v} \quad \text{com} \quad t \in \mathbb{R} \]

![Equações vetoriais de uma reta.](/diagrams/algebrica/vector-equation-line-1.png)

Aqui, \( P_0 \) é um ponto fixo da reta, \( \vec{v} \) é um vetor diretor e \( t \) é um parâmetro real. O ponto \( P \) varia ao longo da reta conforme \( t \) muda.

##### A representação vetorial de uma reta expressa todos os seus pontos de forma compacta e geométrica, tornando imediatamente claros a direção e a posição, e serve como uma ponte natural entre a geometria analítica e a álgebra linear.

## Forma paramétrica

Fixemos agora uma base ortonormal, isto é, um sistema de referência em que os eixos são perpendiculares entre si e os vetores que os definem têm comprimento unitário. Na prática, isso significa que estamos trabalhando no plano cartesiano padrão, em que o eixo x está alinhado com \( \vec{i} = (1, 0) \) e o eixo y com \( \vec{j} = (0, 1) \).

Representemos o ponto fixo \( P_0 \) e um ponto genérico \( P \) usando coordenadas:

\[P_0 = (x_0, y_0) \quad \text{e} \quad P = (x, y) \]

Usando a equação vetorial da reta, obtemos:

\[\begin{align} P - P_0 &= (P - O) - (P_0 - O)\\\\[0.5em] &= (x - x_0)\vec{i} + (y - y_0)\vec{j} \end{align} \]

Levemos agora em conta o fato de que, em uma base ortonormal, qualquer vetor pode ser decomposto ao longo dos eixos x e y. Em outras palavras:

\[\vec{v} = \text{(deslocamento ao longo de x)} \cdot \vec{i} + \text{(deslocamento ao longo de y)} \cdot \vec{j} \]

Portanto, o termo \( t\vec{v} \) no lado direito da equação vetorial da reta pode ser escrito como:

\[\vec{v} = k\vec{i} + h\vec{j} \]

de modo que a expressão se torna:

\[t\vec{v} = t(k\vec{i} + h\vec{j}) \]

Podemos agora reescrever a equação vetorial da reta como:

\[(x - x_0)\vec{i} + (y - y_0)\vec{j} = tk\vec{i} + th\vec{j} \]

Igualando as componentes ao longo das direções \( \vec{i} \) e \( \vec{j} \), obtemos o seguinte sistema de **equações paramétricas**:

\[\begin{cases} x = x_0 + kt \\\\[0.5em] y = y_0 + ht \end{cases} \]

## Exemplo

Vamos encontrar as equações paramétricas da reta que passa pelos pontos:

\[P_0 = (2, 1) \quad \text{e} \quad P = (5, 4) \]


Para definir uma reta parametricamente, precisamos de um ponto e de uma direção. Como tanto \( P_0 \) quanto \( P \) pertencem à reta, podemos calcular o vetor diretor \( \vec{v} \) subtraindo suas coordenadas:

\[\vec{v} = P - P_0 = (5 - 2, 4 - 1) = (3, 3) \]

Esse vetor nos diz como nos mover ao longo da reta partindo de \( P_0 \): para cada 3 unidades na direção x, deslocamo-nos 3 unidades na direção y. Usamos agora a forma paramétrica da reta, que expressa cada coordenada como função de um parâmetro \( t \):

\[\begin{cases} x = x_0 + kt \\\\[0.5em] y = y_0 + ht \end{cases} \quad \text{com } t \in \mathbb{R} \]

No nosso caso, temos:

  * Coordenadas de \( P_0 \): \( x_0 = 2 \), \( y_0 = 1 \)
  * componentes do vetor diretor \( \vec{v} \): \( k = 3 \), \( h = 3 \)


Substituindo nas equações, obtemos:

\( \begin{cases} x = 2 + 3t \\\\[0.5em] y = 1 + 3t \end{cases} \quad \text{com } t \in \mathbb{R} \)

Esse sistema descreve todos os pontos da reta que passa por \( (2, 1) \) e \( (5, 4) \). Variando \( t \), podemos gerar todos os pontos ao longo da reta em ambas as direções.

##### Este método funciona para quaisquer dois pontos: encontrando o vetor diretor e usando a forma paramétrica, podemos sempre descrever a reta inteira.

## Em que diferem as formas vetorial e paramétrica de uma reta?

A forma vetorial descreve a reta geometricamente: ela constrói cada ponto \( P \) partindo de um ponto fixo \( P_0 \) e movendo-se na direção de um vetor \( \vec{v} \). Ela se apresenta assim:

\[P = P_0 + t\vec{v} \]

A forma paramétrica pega essa mesma regra e a escreve em termos de coordenadas, uma equação para cada eixo, usando as componentes do vetor diretor:

\[\begin{cases} x = x_0 + kt \\\\[0.5em] y = y_0 + ht \end{cases} \quad t \in \mathbb{R} \]

As duas formas descrevem o mesmo conjunto de pontos. A forma vetorial é compacta e geométrica; a forma paramétrica é explícita e pronta para cálculos. Use a que fizer mais sentido para o problema que você está resolvendo, elas são matematicamente idênticas.
