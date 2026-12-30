# Planos Tangentes a Superfícies Parametrizadas

## O Vetor Normal

Para uma superfície dada como um gráfico \(z=f(x,y)\), um vetor normal é \(\langle f_x,f_y,-1\rangle\). As duas primeiras componentes descrevem como a superfície se inclina nas direções dos eixos coordenados, e a última componente fixa a escala vertical. Em um ponto \((x_0,y_0)\), substitua o ponto nas derivadas parciais para obter um vetor normal numérico.

Para uma superfície parametrizada \(\mathbf r(u,v)\), a normal é o produto vetorial \(\mathbf r_u\times\mathbf r_v\). Os dois vetores tangentes geram o plano tangente, e o produto vetorial entre eles é perpendicular a ambos. A ordem do produto vetorial altera o sinal da normal, mas não o plano que ela define.

## O Plano Tangente

O plano tangente em um ponto é o plano que passa por esse ponto com o vetor normal recém-calculado. Para um gráfico, sua equação pode ser escrita como \(z=f(x_0,y_0)+f_x(x_0,y_0)(x-x_0)+f_y(x_0,y_0)(y-y_0)\). Esta é a aproximação linear da superfície nas proximidades do ponto, e é o análogo, para superfícies, da reta tangente.

O plano tangente é útil para estimativas. Deslocar uma pequena distância na direção \(x\) altera a altura em aproximadamente \(f_x\) vezes essa distância, e de modo análogo para \(y\). A aproximação é exata apenas para um plano, e o erro cresce à medida que o ponto se afasta do ponto de tangência.

## Superfícies Parametrizadas

Uma superfície parametrizada usa dois parâmetros, frequentemente escritos como \(u\) e \(v\). As derivadas parciais em relação a esses parâmetros são tangentes à superfície, e o produto vetorial entre elas fornece uma normal. Se o produto vetorial se anula em um ponto, a parametrização é singular ali e o plano tangente pode não estar definido por esse método.

Quando a superfície é dada implicitamente por \(F(x,y,z)=0\), uma normal é o gradiente \(\nabla F\). As três descrições, gráfico, parametrização e equação implícita, levam ao mesmo plano geométrico. Escolher a descrição que torna as derivadas mais simples faz parte de resolver o problema com eficiência.
