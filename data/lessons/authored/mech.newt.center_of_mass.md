# Centro de massa de sistemas de partículas

Jogue uma chave inglesa girando pelo ar e cada ponta e cabo traça uma curva em laço vertiginosa — exceto um ponto especial dentro da chave que desliza ao longo de uma parábola limpa e simples, exatamente como uma partícula pontual. Esse ponto é o centro de massa: a posição média ponderada pela massa de cada pedaço do sistema. Encontrar o centro de massa reduz o movimento de translação do conjunto de montagens arbitrariamente complexas, placas compostas e sólidos contínuos a uma única coordenada pontual.

## Definição

Para um sistema discreto de $N$ partículas pontuais com massas $m_i > 0$ ($\text{kg}$, massa total $M = \sum_{i=1}^N m_i$) em posições $\mathbf{r}_i$ ($\text{m}$) em um referencial cartesiano escolhido, o vetor posição do centro de massa ($\text{m}$, dimensão $[L]$) é
$$\mathbf{R}_{\text{cm}} = \frac{1}{M}\sum_{i=1}^{N} m_i \mathbf{r}_i.$$
Para um corpo contínuo com densidade de massa $\rho(\mathbf{r})$ ($\text{kg/m}^3$) ocupando um volume $V$, a soma se torna uma integral:
$$\mathbf{R}_{\text{cm}} = \frac{1}{M}\int_V \mathbf{r}\,\rho(\mathbf{r})\,dV, \qquad M = \int_V \rho(\mathbf{r})\,dV.$$
O centro de massa é uma propriedade intrínseca geométrico-mássica do corpo: deslocar a origem do sistema de coordenadas por $\mathbf{r}_0$ desloca $\mathbf{R}_{\text{cm}}$ pelo mesmo vetor, deixando sua localização no corpo inalterada.

## Conjuntos discretos de partículas em uma e duas dimensões

Calcular $\mathbf{R}_{\text{cm}}$ coordenada por coordenada fornece $X_{\text{cm}} = (\sum m_i x_i)/M$ e $Y_{\text{cm}} = (\sum m_i y_i)/M$. Para duas massas $m_1$ e $m_2$ separadas por uma distância $d$, o centro de massa está sobre o segmento de reta entre elas, a uma distância $m_2 d/(m_1 + m_2)$ de $m_1$ — sempre mais próximo da massa mais pesada.

## Hastes contínuas e corpos compostos com recortes

Para uma haste unidimensional de comprimento $L$ ao longo de $[0, L]$ com densidade linear de massa $\lambda(x)$ ($\text{kg/m}$), $X_{\text{cm}} = \frac{\int_0^L x\lambda(x)\,dx}{\int_0^L \lambda(x)\,dx}$. Para um corpo uniforme composto por formas mais simples, cada subcorpo pode ser reduzido a uma massa pontual em seu próprio centro de massa. Furos ou recortes são tratados por superposição usando massa negativa:
$$X_{\text{cm}} = \frac{M_{\text{full}} X_{\text{full}} - M_{\text{hole}} X_{\text{hole}}}{M_{\text{full}} - M_{\text{hole}}}.$$

## Velocidade do centro de massa e invariância sob deslocamentos internos

Derivar $\mathbf{R}_{\text{cm}}$ em relação ao tempo fornece a velocidade do centro de massa
$$\mathbf{V}_{\text{cm}} = \frac{1}{M}\sum_{i=1}^{N} m_i \mathbf{v}_i = \frac{\mathbf{P}_{\text{tot}}}{M}.$$
Se um sistema inicialmente em repouso sofre força externa resultante nula (como uma pessoa caminhando sobre um barco sem atrito), $\mathbf{V}_{\text{cm}} = \mathbf{0}$ e $\Delta \mathbf{R}_{\text{cm}} = \mathbf{0}$, logo $\sum m_i \Delta\mathbf{r}_i = \mathbf{0}$.

## Dedução

Considere uma haste ao longo de $0 \le x \le L$ cuja densidade linear cresce linearmente a partir de zero na extremidade esquerda: $\lambda(x) = \alpha x$ (com $\alpha$ em $\text{kg/m}^2$). Calcule a massa total:
$$M = \int_0^L \alpha x\,dx = \frac{1}{2}\alpha L^2.$$
Calcule o primeiro momento de massa em relação a $x = 0$:
$$\int_0^L x\lambda(x)\,dx = \int_0^L \alpha x^2\,dx = \frac{1}{3}\alpha L^3.$$
Dividindo, obtém-se $X_{\text{cm}} = (\frac{1}{3}\alpha L^3)/(\frac{1}{2}\alpha L^2) = \frac{2}{3}L$. A constante $\alpha$ se cancela, e o centro de massa fica a dois terços do caminho em direção à extremidade mais pesada, coincidindo com o baricentro de um triângulo retângulo.

## Exemplo resolvido

Três massas pontuais estão no plano $xy$: $m_1 = 2\text{ kg}$ em $(1, 2)\text{ m}$, $m_2 = 3\text{ kg}$ em $(6, 2)\text{ m}$ e $m_3 = 5\text{ kg}$ em $(4, 8)\text{ m}$. Encontre as coordenadas do centro de massa $(X_{\text{cm}}, Y_{\text{cm}})$.

Primeiro, some a massa total: $M = 2 + 3 + 5 = 10\text{ kg}$. Calcule a coordenada $x$:
$$X_{\text{cm}} = \frac{2(1) + 3(6) + 5(4)}{10} = \frac{2 + 18 + 20}{10} = \frac{40}{10} = 4\text{ m}.$$
Calcule a coordenada $y$:
$$Y_{\text{cm}} = \frac{2(2) + 3(2) + 5(8)}{10} = \frac{4 + 6 + 40}{10} = \frac{50}{10} = 5\text{ m}.$$
Verificação dimensional: o numerador tem unidades $\text{kg}\cdot\text{m}$ e o denominador tem unidades $\text{kg}$, resultando em metros. Observe que $(4, 5)\text{ m}$ está dentro do triângulo formado pelas três massas e mais próximo da massa mais pesada $m_3$.

## Casos limites e validade

Se todas as massas forem iguais ($m_i = m$), $\mathbf{R}_{\text{cm}}$ se reduz à média geométrica $\frac{1}{N}\sum \mathbf{r}_i$. Se $m_1 \gg m_2$, $\mathbf{R}_{\text{cm}} \to \mathbf{r}_1$. Note que o centro de massa coincide com o centro de gravidade apenas em um campo gravitacional uniforme $\mathbf{g}$; para um satélite enorme orbitando próximo a um planeta, onde $\mathbf{g}(\mathbf{r})$ varia ao longo do corpo, o centro de gravidade se desloca ligeiramente em direção ao planeta em relação ao centro de massa.

### Erro comum

Os estudantes às vezes supõem que o centro de massa deve estar dentro do material sólido de um objeto, ou calculam a média das coordenadas sem ponderar pela massa. Para um anel oco, uma ferradura ou um bumerangue, o centro de massa fica claramente no espaço vazio, fora do material.

## Conceitos relacionados

Esta aula se baseia em Pares ação-reação e a terceira lei de Newton e em Massa a partir de densidade variável. Ela prepara o terreno para Forças internas e dinâmica de muitas partículas e para Análise de colisões no referencial do centro de massa.
