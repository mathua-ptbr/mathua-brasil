> Conteúdo adaptado de [Algebrica](https://algebrica.org/numerical-integration/), CC BY-NC 4.0

## Integrais sem primitivas elementares

1.O [Teorema Fundamental do Cálculo](<../fundamental-theorem-of-calculus/>) fornece uma maneira de calcular uma [integral definida](<../definite-integrals/>). Se existe uma primitiva, o valor da integral torna-se a diferença entre os extremos do intervalo. No entanto, muitos integrandos não possuem uma primitiva expressável por [funções](<../functions>) elementares, e métodos como a [substituição](<../integration-by-substitution/>), a [integração por partes](<../integration-by-parts/>) e a [substituição de Weierstrass](<../the-weierstrass-substitution/>) frequentemente não conseguem produzir uma forma fechada.

2.Um exemplo típico é fornecido pela integral a seguir, que aparece na teoria da [distribuição normal](<../normal-distribution>) e cujo integrando não possui primitiva dentro das funções elementares:

$$\int_0^1 e^{-x^2}\\\\\,dx$$

3.A mesma dificuldade ocorre com integrais que contêm $\sin(x)/x$, com integrais elípticas e com uma ampla classe de expressões envolvendo combinações de termos algébricos e transcendentes.

4.A avaliação numérica de tais integrais segue um caminho conceitual diferente. Em vez de procurar uma expressão simbólica exata, constrói-se uma aproximação cuja precisão pode ser controlada e melhorada conforme necessário. O ramo da análise que estuda esses procedimentos é chamado de integração numérica, sendo este último termo uma lembrança da origem geométrica da integral como a área de uma região plana.

> 5.
> 
> Os métodos numéricos tornam-se indispensáveis quando o caminho analítico é indisponível ou proibitivamente caro, mas quando existe uma primitiva e ela é razoavelmente acessível, a avaliação exata por meio do Teorema Fundamental do Cálculo continua sendo o método de escolha.

## Princípio geral de uma fórmula de quadratura

6.A integração numérica repousa sobre a mesma construção que define a [integral de Riemann](<../riemann-integrability-criteria/>): o intervalo de integração é particionado em um número finito de subintervalos, o integrando é substituído em cada subintervalo por uma função mais simples cuja integral é conhecida exatamente, e a área total é aproximada somando as contribuições das peças individuais. A qualidade da aproximação é determinada por dois fatores: a largura dos subintervalos e a ordem de precisão da regra local.

![O intervalo [a, b] foi dividido em 6 subintervalos de largura h , cuja soma fornece uma aproximação inferior da área do trapézio curvilíneo.](/diagrams/algebrica/numerical-integration-1.svg)

7.Considere uma partição uniforme do intervalo $[a,b]$:

$$ a = x_0 < x_1 < \cdots < x_n = b \quad x_k = a + k h $$

8.com passo constante:

$$ h = \frac{b-a}{n} $$

9.Uma fórmula de quadratura aproxima a integral por uma combinação linear finita de valores do integrando nos nós da partição:

$$ F_1 = \int_a^b f(x)\\\\\,dx \approx \sum_{k=0}^{n} w_k\\\\,f(x_k) $$

10.Os coeficientes $w_k$ são chamados de pesos, e sua escolha determina o método específico. Os esquemas mais simples surgem ao interpolar o integrando em cada subintervalo, ou em cada grupo de subintervalos consecutivos, por um polinômio de baixo grau, e então integrar esse polinômio exatamente. O grau do polinômio interpolador determina tanto a forma da fórmula resultante quanto sua ordem de precisão.

11.**Definição 1.** Diz-se que uma regra de quadratura tem grau de exatidão $m$ se integra exatamente todo polinômio de grau no máximo $m$.

> 12.
> 
> Essa noção fornece uma medida teórica útil da precisão de um método, e é o ponto de partida para a construção de fórmulas mais refinadas, como as regras de quadratura de Gauss.

## As regras do retângulo e do ponto médio

13.A regra de quadratura mais elementar aproxima o integrando em cada subintervalo por uma constante. Dependendo de se escolher o valor do integrando no extremo esquerdo, no extremo direito ou no ponto médio, obtêm-se três variantes da regra do retângulo. As versões à esquerda e à direita reproduzem as somas de Riemann já encontradas na construção da integral definida. A versão do ponto médio merece atenção especial por sua precisão superior e pela simetria de sua construção. Introduzindo os pontos médios dos subintervalos:

$$ \bar{x}_k = \frac{x_{k-1} + x_k}{2} $$

14.a regra do ponto médio em um único subintervalo é:

$$ \int_{x_{k-1}}^{x_k} f(x)\\\\\,dx \approx h\\\\,f(\bar{x}_k) $$

15.Somando as contribuições locais sobre todos os subintervalos, obtém-se a fórmula do ponto médio composta:

$$ F_2 = \int_a^b f(x)\\\\\,dx \approx h \sum_{k=1}^{n} f(\bar{x}_k) $$

16.**Teorema 1.** Quando o integrando é de classe $C^2$ em $[a,b]$, o erro cometido pela fórmula $F_2$ satisfaz a cota:

$$ \left| \int_a^b f(x)\\\\\,dx - h\sum_{k=1}^{n} f(\bar{x}_k) \right| \le \frac{(b-a)\\\\\,h^2}{24} \max_{x \in [a,b]} |f''(x)| $$

17.O erro, portanto, decresce como $h^2$, e reduzir $h$ pela metade reduz a cota por um fator de 4. Isso já é uma melhoria clara em relação às regras do retângulo à esquerda e à direita, cujo erro escala linearmente com $h$ e que, portanto, convergem muito mais lentamente para o valor exato da integral.

> 18.
> 
> A regra do ponto médio integra exatamente todo polinômio de grau no máximo um. A razão geométrica é que a área de um retângulo cuja base coincide com o subintervalo e cuja altura é igual ao valor de uma função afim no ponto médio é exatamente a integral da função afim sobre o subintervalo. Esse grau de exatidão é a origem da convergência de segunda ordem.

## A regra do trapézio

19.Uma aproximação mais precisa é obtida substituindo o integrando em cada subintervalo não por uma constante, mas por uma função afim, ou seja, o segmento que une os dois pontos do gráfico $(x_{k-1}, f(x_{k-1}))$ e $(x_k, f(x_k))$. A região sob esse segmento é um trapézio, e sua área é igual à média das duas ordenadas multiplicada pela base.

![Cada subintervalo gera um trapézio: h é a base, enquanto f(x ₖ₋ ₁) e f(x ₖ ) são as duas alturas usadas para aproximar a área sob a curva.](/diagrams/algebrica/numerical-integration-2.svg)

20.A fórmula local é:

$$ \int_{x_{k-1}}^{x_k} f(x)\\\\\,dx \approx \frac{h}{2}\bigl[f(x_{k-1}) + f(x_k)\bigr] $$

21.Somando sobre todos os subintervalos e observando que cada nó interno pertence a dois subintervalos adjacentes e, portanto, aparece com multiplicidade dois na soma global, obtém-se a fórmula do trapézio composta:

$$ F_3 = \int_a^b f(x)\\\\\,dx \approx \frac{h}{2}\Bigl[f(a) + f(b) + 2 \sum_{k=1}^{n-1} f(x_k)\Bigr] $$

22.**Teorema 2.** Se o integrando é de classe $C^2$ em $[a,b]$, o erro da fórmula do trapézio composta admite a cota:

$$ \left| \int_a^b f(x)\\\\\,dx - \frac{h}{2}\Bigl[f(a) + f(b) + 2 \sum_{k=1}^{n-1} f(x_k)\Bigr] \right| \le \frac{(b-a)\\\,h^2}{12} \max_{x \in [a,b]} |f''(x)| $$

23.O decaimento é novamente de ordem $h^2$, e o comportamento assintótico coincide com o da regra do ponto médio. A constante que aparece na cota do trapézio é, no entanto, duas vezes maior que a da regra do ponto médio, de modo que os dois métodos são comparáveis em ordem de convergência, mas a regra do ponto médio é ligeiramente mais precisa na constante dominante.

> 24.
> 
> As regras do trapézio e do ponto médio compartilham o mesmo grau de exatidão, a saber, um. A razão pela qual a fórmula do trapézio carrega uma constante de erro maior está no fato de que ela amostra o integrando apenas nos extremos de cada subintervalo, onde o erro da interpolação polinomial tende a ser maior, enquanto a regra do ponto médio amostra no centro, onde esse erro é naturalmente menor. Essa observação já sugere que nem todas as estratégias de amostragem são igualmente eficientes, uma ideia que está no cerne das regras de quadratura de Gauss.

## A regra de Simpson

25.Um ganho substancial de precisão é obtido aproximando o integrando em um par de subintervalos consecutivos por um polinômio de grau dois, em vez de por uma função afim por partes. A construção procede da seguinte forma. Considere três nós consecutivos igualmente espaçados $x_{k-1}, x_k, x_{k+1}$, e seja $P(x)$ o único polinômio de grau no máximo dois que passa pelos três pontos $(x_{k-1}, f(x_{k-1}))$, $(x_k, f(x_k))$, $(x_{k+1}, f(x_{k+1}))$. A integral desse polinômio sobre o par de subintervalos pode ser calculada em forma fechada, por exemplo integrando a representação de Lagrange de $P(x)$, e o resultado é:

$$ \int_{x_{k-1}}^{x_{k+1}} P(x)\\\\\,dx = \frac{h}{3}\bigl[f(x_{k-1}) + 4 f(x_k) + f(x_{k+1})\bigr] $$

26.Substituindo essa expressão no lugar da integral exata, obtém-se a fórmula de Simpson em um único par de subintervalos. Para a versão composta, o número de subdivisões $n$ deve ser par, de modo que todo o intervalo possa ser coberto por $n/2$ pares consecutivos que não se sobrepõem. Agrupando os nós adequadamente, chega-se à fórmula de Simpson composta:

$$ F_4 = \int_a^b f(x)\\\\\,dx \approx \frac{h}{3}\Bigl[f(a) + f(b) + 4 \sum_{k \text{ odd}} f(x_k) + 2 \sum_{k \text{ even}} f(x_k)\Bigr] $$

27.onde a soma dos índices ímpares se estende sobre $k = 1, 3, \dots, n-1$ e a soma dos índices pares se estende sobre os nós pares internos $k = 2, 4, \dots, n-2$. Quando o integrando é de classe $C^4$ em $[a,b]$, o erro da fórmula de Simpson composta satisfaz:

$$ \left| \int_a^b f(x)\\\\\,dx - S_n \right| \le \frac{(b-a)\\\,h^4}{180} \max_{x \in [a,b]} |f^{(4)}(x)| $$

28.onde $S_n$ representa o lado direito da fórmula $F_4$. O erro agora decresce como a quarta potência do passo, e reduzir $h$ pela metade reduz a cota por um fator de dezesseis. Isso representa uma melhoria dramática em relação ao comportamento de segunda ordem das regras do trapézio e do ponto médio, e explica por que a fórmula de Simpson ocupou historicamente um papel central na quadratura numérica.

> 29.
> 
> Embora a regra de Simpson seja construída interpolando um [polinômio](<../polynomials>) de grau dois, um cancelamento adicional de termos simétricos na expansão do erro faz com que a regra seja exata também em polinômios de grau três. O grau de exatidão é, portanto, três, e não dois, e o ganho de duas ordens de precisão em relação à regra do trapézio é a manifestação desse fenômeno afortunado.

## Comparação e ordem de convergência

30.As três fórmulas discutidas até aqui pertencem à família das regras de Newton-Cotes de ordem baixa, caracterizadas pelo uso de nós igualmente espaçados e pela integração de um interpolador polinomial de grau fixo. A ordem de convergência resume em um único número a taxa com que o erro decresce à medida que o número de subdivisões cresce. A tabela a seguir reúne as informações relevantes.

Regra| Grau de exatidão| Erro global  
---|---|---  
Ponto médio| 1| $O(h^2)$  
Trapézio| 1| $O(h^2)$  
Simpson| 3| $O(h^4)$  
  
31.A consequência qualitativa é impressionante. Para dividir o erro por um fator de cem, basta aproximadamente triplicar o número de subdivisões ao usar o método de Simpson, enquanto a regra do trapézio exigiria multiplicar esse número por dez. Como o custo de um método de quadratura é dominado pelo número de avaliações do integrando, e como cada avaliação pode ser cara em aplicações reais, a vantagem prática da regra de Simpson é considerável.

> 32.
> 
> A diferença qualitativa entre convergência de segunda e de quarta ordem é decisiva em qualquer contexto em que se exija alta precisão com um orçamento limitado de avaliações da função. É por isso que a regra de Simpson, e as fórmulas de Newton-Cotes de ordem superior obtidas por construções análogas, ocupam uma posição privilegiada entre os métodos elementares de quadratura.

## Exemplo 1

33.Ilustramos o uso das regras do trapézio e de Simpson na integral:

$$ \int_0^1 e^{-x^2}\\\\\,dx $$

34.O integrando é o núcleo da função erro de Gauss e não admite primitiva expressável em forma elementar, de modo que a integral não pode ser calculada pelo [Teorema Fundamental do Cálculo](<../fundamental-theorem-of-calculus/>) de nenhuma maneira direta. O valor de referência, obtido com precisão arbitrária, é aproximadamente 0,7468241328, e fornece um parâmetro de comparação com o qual nossas aproximações podem ser testadas.

35.Escolhemos $n = 4$ subintervalos de largura igual $h = 1/4$. Os nós da partição e os valores correspondentes do integrando estão listados na tabela a seguir.

k| $x_k$| $f(x_k) = e^{-x_k^2}$  
---|---|---  
0| 0,00| 1,000000  
1| 0,25| 0,939413  
2| 0,50| 0,778801  
3| 0,75| 0,569783  
4| 1,00| 0,367879  
  
36.Aplicando a fórmula do trapézio composta $(3)$, os valores dos extremos contribuem com peso um e os três valores internos contribuem com peso dois. Uma substituição direta fornece:

$$ \begin{align} T_4 &= \frac{0.25}{2} \, \Bigl[1.000000 + 0.367879 + 2(0.939413 + 0.778801 + 0.569783)\Bigr] \\\\\\\\[0pt] &= 0.125 \, (1.367879 + 4.575994) \\\\\\\\[3pt] &= 0.742984 \end{align} $$

37.A discrepância em relação ao valor de referência é aproximadamente $3,84 \times 10^{-3}$, o que é consistente com a cota de erro de segunda ordem que governa a regra do trapézio.

38.Aplicando a fórmula de Simpson composta $(4)$, os nós de índice ímpar $x_1$ e $x_3$ contribuem com peso quatro e o nó interno de índice par $x_2$ contribui com peso dois. Uma substituição direta fornece:

$$\begin{align} S_4 &= \frac{0.25}{3} \, \Bigl[1.000000 + 0.367879 + 4(0.939413 + 0.569783) + 2(0.778801)\Bigr]\\\\\\\\[0pt] &= \frac{1}{12} \, (1.367879 + 6.036784 + 1.557602) \\\\\\\\[3pt] &= 0.746855 \end{align}$$

39.A discrepância em relação ao valor de referência é agora aproximadamente $3,1 \times 10^{-5}$, mais de duas ordens de magnitude menor que o erro do trapézio obtido com o mesmo número de nós. A comparação confirma, em um contexto concreto, a previsão teórica de que a regra de Simpson produz resultados de qualidade muito superior à regra do trapézio com o mesmo custo computacional.

## Além de Newton-Cotes

40.Os métodos apresentados acima são os representantes mais simples de um panorama muito maior de técnicas de quadratura. A família de Newton-Cotes pode ser estendida a interpoladores de grau mais alto, embora as fórmulas resultantes desenvolvam pesos oscilatórios e percam estabilidade além do grau sete ou aproximadamente isso, sendo, portanto, raramente usadas na prática. Uma ideia mais poderosa é abandonar a suposição de nós igualmente espaçados e escolher tanto os nós quanto os pesos de modo a maximizar o grau de exatidão para um número fixo de avaliações.

41.O resultado é a família das regras de quadratura de Gauss, na qual $n$ nós são suficientes para integrar exatamente todo polinômio de grau no máximo $2n - 1$. Estreitamente relacionadas estão os métodos adaptativos, que subdividem o intervalo de integração mais finamente nas regiões onde o integrando varia rapidamente e mais grosseiramente onde ele é bem comportado, e o método de Romberg, que combina várias estimativas trapezoidais com passos diferentes para extrair um valor muito mais preciso por meio da extrapolação de Richardson.

42.A quadratura numérica também exige cuidado quando aplicada a [integrais impróprias](<../improper-integrals/>), a integrandos com comportamento rapidamente oscilatório, ou a funções que se aproximam de uma singularidade dentro ou na fronteira do intervalo. Em todos esses casos, as regras elementares introduzidas nesta aula perdem precisão e devem ser modificadas, seja por uma transformação analítica preliminar que remova a singularidade, seja por métodos especializados adaptados à situação específica.

43.O arcabouço aqui delineado, no entanto, contém os ingredientes conceituais essenciais sobre os quais as técnicas mais avançadas são construídas, e é o ponto de partida natural para qualquer estudo mais aprofundado de análise numérica.

Técnica

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Avançado

1

Requer

0

Habilita

Os conceitos a seguir, [Integrais Definidas](https://algebrica.org/definite-integrals/), são exigidos como pré-requisitos para este verbete.
