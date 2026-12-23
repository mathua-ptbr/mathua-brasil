> Conteúdo adaptado de [Algebrica](https://algebrica.org/exponential-function/), CC BY-NC 4.0

## Introdução

1.A função exponencial é uma [função](<../functions/>) da forma:

$$f(x) = a^x, \quad a \in \mathbb{R}^+, \quad a \neq 1$$

2.Para qualquer base $a > 0,$ o gráfico da função exponencial $y = a^x$ sempre intersecta o eixo y no ponto $(0, 1),$ porque $a^0 = 1.$ Ele fica inteiramente acima do eixo x, já que $a^x > 0$ para todo $x \in \mathbb{R},$ e nunca intersecta o eixo x, portanto $a^x \neq 0$ para qualquer $x$ real. O comportamento da função depende do valor da base $a,$ e distinguem-se três casos.

## Leis dos expoentes

3.As regras que valem para [potências](<../powers/>) de [expoente inteiro](<../integers/>) estendem-se a todo expoente real, desde que a base seja positiva. Para todos os [números reais](<../real-numbers/>) $x$ e $y$ e bases $a, b > 0$:

$$ \begin{align} a^{x+y} &= a^x a^y \\\\[6pt] (a^x)^y &= a^{xy} \\\\[6pt] (ab)^x &= a^x b^x \end{align} $$

4.A primeira identidade é a equação funcional da função exponencial, pois transforma uma soma no expoente em um produto de valores. Juntamente com $a^0 = 1,$ ela fixa o valor de um expoente negativo. Fazendo $y = -x$ obtém-se $a^x a^{-x} = a^0 = 1,$ logo:

$$a^{-x} = \frac{1}{a^x}$$

5.Um expoente negativo inverte a potência positiva correspondente, o que está de acordo com o fato de que $a^x$ permanece positivo para todo $x$ real.

## Propriedades para $a$ maior que um

6.Quando $a > 1,$ a função exponencial $y = a^x$ é [estritamente crescente](<../increasing-and-decreasing-functions/>) em $\mathbb{R}.$

![O gráfico da função exponencial fica sempre acima do eixo x.](/diagrams/algebrica/exponential-function-1.svg)

7.

  * [Domínio](<../determining-the-domain-of-a-function/>): $\mathbb{R}$
  * Imagem: $\mathbb{R}^+$
  * Monotonicidade: a função é estritamente crescente em $\mathbb{R}$
  * A função é bijetora de $\mathbb{R}$ em $\mathbb{R}^+$
  * A função é [contínua](<../continuous-functions/>) e diferenciável em $\mathbb{R}$
  * A função não tem [pontos de máximo ou de mínimo](<../maximum-minimum-and-inflection-points/>)


8.Os limites quando $x$ tende aos extremos do domínio são:

$$ \begin{align} \lim_{x \to -\infty} a^x &= 0^+ \\\\[6pt] \lim_{x \to +\infty} a^x &= +\infty \end{align} $$

> 9.
> 
> Quando $a > 1,$ a função exponencial cresce sem limite quando $x \to +\infty$ e se aproxima de zero por cima quando $x \to -\infty.$ Cada aumento de uma unidade em $x$ multiplica o valor da função pelo fator constante $a.$

## Propriedades para $a$ entre zero e um

10.Quando $0 < a < 1,$ a função exponencial $y = a^x$ é estritamente decrescente em $\mathbb{R}.$

![Quando a base a está entre 0 e 1, a função é decrescente.](/diagrams/algebrica/exponential-function-2.svg)

11.

  * Domínio: $\mathbb{R}$
  * Imagem: $\mathbb{R}^+$
  * Monotonicidade: a função é estritamente decrescente em $\mathbb{R}$
  * A função é bijetora de $\mathbb{R}$ em $\mathbb{R}^+$
  * A função é contínua e diferenciável em $\mathbb{R}$
  * A função não tem pontos de máximo ou de mínimo


12.Os limites quando $x$ tende aos extremos do domínio são:

$$ \begin{align} \lim_{x \to -\infty} a^x &= +\infty \\\\[6pt] \lim_{x \to +\infty} a^x &= 0^+ \end{align} $$

> 13.
> 
> Quando $0 < a < 1,$ a função exponencial decresce sem limite quando $x \to -\infty$ e se aproxima de zero por cima quando $x \to +\infty.$ Cada aumento de uma unidade em $x$ multiplica o valor da função pelo fator constante $a,$ que é menor que um.

## Propriedades para $a$ igual a um

14.Quando $a = 1,$ a função exponencial reduz-se à função constante $y = 1^x = 1,$ que é excluída da definição padrão. Seu gráfico é uma reta horizontal na altura $y = 1.$

![Quando a = 1, a função é paralela ao eixo x.](/diagrams/algebrica/exponential-function-3.svg)

15.

  * Domínio: $\mathbb{R}$
  * Imagem: $\\{1\\}$
  * Monotonicidade: a função é constante em $\mathbb{R}$
  * A função é contínua e diferenciável em $\mathbb{R}$


## Relação com a função logarítmica

16.A função exponencial $y = a^x$ é a [inversa](<../inverse-function/>) da [função logarítmica](<../logarithmic-function/>) $y = \log_a(x),$ desde que $a > 0$ e $a \neq 1.$ Essa relação de inversão significa:

$$a^{\log_a(x)} = x, \qquad \log_a(a^x) = x$$

17.Quando a base $a$ é igual ao [número de Euler](<../euler-number-limit-sequence/>) $e \approx 2,71828,$ a função é a função exponencial natural:

$$f(x) = e^x$$

## Crescimento e decaimento exponencial

18.A função exponencial natural é caracterizada por uma equação diferencial juntamente com uma condição inicial. É a única função cuja taxa de variação é igual ao seu valor em cada ponto e cujo valor na origem é um:

$$f'(x) = f(x), \qquad f(0) = 1$$

19.De modo mais geral, uma grandeza que varia a uma taxa proporcional ao seu tamanho atual satisfaz $f'(t) = k f(t),$ e as soluções dessa equação são exatamente as funções:

$$f(t) = C e^{kt}$$

20.Aqui $k$ é a taxa proporcional de variação, e $C = f(0)$ é o valor no instante inicial $t = 0.$ O sinal de $k$ determina o comportamento. Quando $k > 0$ a grandeza cresce, multiplicando-se por um fator fixo a cada intervalo de tempo fixo; quando $k < 0$ ela decai em direção a zero. Uma população que dobra em intervalos iguais e uma amostra radioativa cuja massa cai por uma proporção fixa em tempos iguais obedecem ambas a essa lei.

21.Para uma grandeza em decaimento, a meia-vida é o tempo $t_{1/2}$ que a reduz à metade de seu valor. Isso decorre de $C e^{k t_{1/2}} = \tfrac{1}{2} C$ tomando o [logaritmo natural](<../logarithms/>) de ambos os lados:

$$t_{1/2} = -\frac{\ln 2}{k}$$

22.A constante $C$ se cancela, então a meia-vida não depende da quantidade inicial. Para uma grandeza em crescimento, o mesmo cálculo fornece o tempo de duplicação $\ln 2 / k.$

23.O mesmo decaimento $e^{-\lambda t}$ descreve a [distribuição exponencial](<../exponential-distribution/>), que modela o tempo de espera entre eventos que ocorrem de forma independente a uma taxa constante $\lambda > 0.$

## Funções exponenciais generalizadas

24.Três casos surgem quando a base ou o expoente é substituído por uma função de $x.$

25.

  * Se a função tem a forma $y = [f(x)]^{g(x)},$ ela está definida nos pontos em que $f(x) > 0$ e $g(x)$ está definida.
  * Se a função tem a forma $y = a^{f(x)}$ com $a > 0$ e $a \neq 1,$ ela está definida onde $f(x)$ estiver definida.
  * Se a função tem a forma $y = [f(x)]^a,$ a condição de domínio depende do sinal do expoente: a função está definida para $f(x) \geq 0$ quando $a \in \mathbb{R}^+,$ e para $f(x) > 0$ quando $a \in \mathbb{R}^-.$


## Limite, derivada e integral

26.O [limite notável](<../remarkable-limits/>) associado à função exponencial natural é:

$$\lim_{x \to 0} \frac{e^x - 1}{x} = 1$$

27.Esse limite mostra que a derivada de $e^x$ na origem é igual a um, de forma consistente com $\frac{d}{dx} e^x = e^x.$ Para uma base geral $a > 0,$ $a \neq 1,$ o limite correspondente é:

$$\lim_{x \to 0} \frac{a^x - 1}{x} = \ln(a)$$

28.A [derivada](<../derivatives/>) da função exponencial decorre diretamente do limite acima. Derivando $a^x$ em relação a $x$ obtém-se:

$$\frac{d}{dx} a^x = a^x \ln(a)$$

$$\frac{d}{dx} e^x = e^x$$

29.Derivando mais uma vez, mostra-se que a função exponencial é [convexa](<../convexity-and-concavity-of-functions/>) para toda base admissível. A segunda derivada é:

$$\frac{d^2}{dx^2} a^x = a^x (\ln a)^2$$

30.Como $a^x > 0$ e $(\ln a)^2 > 0$ sempre que $a \neq 1,$ a segunda derivada permanece positiva para todo $x \in \mathbb{R},$ então o gráfico sempre se curva para cima, tanto quando a função cresce quanto quando decresce.

31.A [integral da função exponencial](<../integral-of-the-exponential-function/>) é obtida invertendo as fórmulas de derivação acima:

$$\int a^x \ dx = \frac{a^x}{\ln(a)} + c$$

$$\int e^x \ dx = e^x + c$$

## Crescimento assintótico

32.A função exponencial cresce mais rápido que qualquer [polinômio](<../polynomial-function/>) ou [função potência](<../power-function/>), e mais devagar que o [fatorial](<../factorial/>). Para qualquer $a > 1$ e qualquer $k > 0$:

$$\lim_{x \to +\infty} \frac{x^k}{a^x} = 0 \qquad \lim_{x \to +\infty} \frac{a^x}{x!} = 0$$

33.Isso estabelece a seguinte hierarquia de taxas de crescimento quando $x \to +\infty$:

$$\log x \ll x^k \ll a^x \ll x!$$

34.A tabela abaixo ilustra essa hierarquia para $a = 2.$

$x$| $\log_2 x$| $x^2$| $2^x$| $x!$  
---|---|---|---|---  
1| 0| 1| 2| 1  
2| 1| 4| 4| 2  
4| 2| 16| 16| 24  
8| 3| 64| 256| 40.320  
16| 4| 256| 65.536| 2,09 × 10¹³  
32| 5| 1024| 4,29 × 10⁹| 2,63 × 10³⁵  
  
> 35.
> 
> A hierarquia $\log x \ll x^k \ll a^x \ll x!$ aparece na análise [assintótica](<../asymptotes/>) e na classificação da [complexidade de algoritmos](<../big-o-notation/>) em ciência da computação, onde os requisitos de tempo e espaço são medidos em relação a essas taxas de crescimento.

## Funções hiperbólicas derivadas da função exponencial

36.Combinando $e^x$ e $e^{-x}$ obtêm-se as funções hiperbólicas, que aparecem na análise e na geometria. As três principais são o [seno hiperbólico](<../hyperbolic-sine-function/>), o [cosseno hiperbólico](<../hyperbolic-sine-and-cosine/>) e a [tangente hiperbólica](<../hyperbolic-tangent-function/>), definidos como segue:

$$\cosh(x) = \frac{e^{x} + e^{-x}}{2} \quad x \in \mathbb{R}$$

$$\sinh(x) = \frac{e^{x} - e^{-x}}{2} \quad x \in \mathbb{R}$$

$$\tanh(x) = \frac{\sinh(x)}{\cosh(x)} \quad x \in \mathbb{R} \quad \tanh(x) \in (-1, 1)$$

37.Como são definidas por meio da função exponencial, as funções hiperbólicas são suaves e diferenciáveis em $\mathbb{R}.$ A função $\tanh(x)$ é limitada, ao contrário de $\sinh(x)$ e $\cosh(x),$ que crescem sem limite quando $x \to \pm\infty.$

> 38.
> 
> Suas definições espelham as das [funções trigonométricas](<../sine-and-cosine/>), com a diferença de que $\cosh$ e $\sinh$ parametrizam a [hipérbole](<../hyperbola/>) unitária $x^2 - y^2 = 1$ em vez da [circunferência unitária](<../unit-circle/>) $x^2 + y^2 = 1.$

O Gráfico

Conceito

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Intermediário

1

Requer

6

Habilita

Os conceitos a seguir, [Funções](https://algebrica.org/functions/), são exigidos como pré-requisitos para este verbete.
