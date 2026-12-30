> Conteúdo adaptado de [Algebrica](https://algebrica.org/euler-number-limit-sequence/), CC BY-NC 4.0

## Como uma sequência revela $e$

1.O número de Euler, denotado por $e$, é uma das constantes mais importantes da matemática. Há várias maneiras equivalentes de introduzi-lo: por meio de [séries](<../series/>) infinitas, por meio da [função exponencial](<../exponential-functions/>) natural, ou por meio do limite de uma [sequência](<../sequences/>). Esta página concentra-se nessa última abordagem.

2.Consideramos a sequência $\\{a_n\\}$ com $n \in \mathbb{N}$ definida pela seguinte expressão:

$$ a_n = \left(1 + \frac{1}{n}\right)^n $$

3.Como mostrado nas seções a seguir, essa sequência é estritamente crescente e limitada superiormente. Pelo teorema da convergência monótona, ela portanto converge para um limite finito. Esse [limite](<../limits/>) é tomado como a definição do número de Euler, e escrevemos:

$$ e := \lim_{n \to \infty} \left(1 + \frac{1}{n}\right)^n $$

4.O símbolo $:=$ indica que esta é uma definição: o número $e$ é introduzido como o valor para o qual a sequência converge. Sua expansão decimal começa como $e \approx 2,71828$, e pode-se mostrar que $e$ é tanto irracional quanto transcendente.

5.Irracionalidade significa que $e$ não pode ser expresso como uma razão de dois [inteiros](<../integers/>), de modo que $e$ pertence ao conjunto dos [números irracionais](<../irrational-numbers/>). A transcendência é uma propriedade mais forte: significa que $e$ não é raiz de nenhuma [equação polinomial](<../polynomial-equations/>) não nula com coeficientes racionais.

6.O gráfico abaixo ilustra como os termos da sequência se comportam à medida que $n$ cresce. Os valores aumentam rapidamente para $n$ pequeno, depois crescem mais lentamente, aproximando-se de $e$ por baixo sem nunca alcançá-lo.

![Para valores grandes de n, a sequência converge para e.](/diagrams/algebrica/euler-number-limit-sequence-1.svg)

> 7.
> 
> Cada termo $a_n$ é estritamente menor que $e$, e a diferença diminui à medida que $n$ cresce, embora a taxa de convergência seja lenta o suficiente para que mesmo valores grandes de $n$ forneçam apenas uma aproximação grosseira do limite.

8.A tabela de valores a seguir ilustra como a sequência se comporta para índices crescentes.

$$ \begin{align} n = 1:& \quad a_1 = \left(1 + \frac{1}{1}\right)^1 = 2 \\\\[6pt] n = 10:& \quad a_{10} = \left(1 + \frac{1}{10}\right)^{10} \approx 2,59374 \\\\[6pt] n = 100:& \quad a_{100} = \left(1 + \frac{1}{100}\right)^{100} \approx 2,70481 \\\\[6pt] n = 1000:& \quad a_{1000} = \left(1 + \frac{1}{1000}\right)^{1000} \approx 2,71692 \end{align} $$

9.Os termos aumentam de forma constante e se aproximam de $e \approx 2,71828$ por baixo, com cada valor sucessivo capturando mais casas decimais do limite. A convergência é monótona, mas lenta: mesmo em $n = 1000$, a aproximação concorda com $e$ apenas até a segunda casa decimal.

## Demonstrando a monotonicidade da sequência

10.Para provar que a sequência $\\{a_n\\}$ é estritamente crescente, expandimos cada termo usando o [Teorema Binomial](<../binomial-theorem/>). Aplicado à expressão $\left(1 + \frac{1}{n}\right)^n$, a expansão fornece o seguinte:

$$ a_n = \sum_{k=0}^{n} \binom{n}{k} \frac{1}{n^k} = \sum_{k=0}^{n} \frac{1}{k!} \cdot \frac{n(n-1)\cdots(n-k+1)}{n^k} $$

11.Cada fator da forma:

$$\frac{n(n-1)\cdots(n-k+1)}{n^k}$$

12.pode ser escrito como um produto de $k$ termos do tipo $\left(1 - \frac{j}{n}\right)$, para $j = 0, 1, \ldots, k-1$. A expansão, portanto, assume a forma:

$$ a_n = \sum_{k=0}^{n} \frac{1}{k!} \prod_{j=0}^{k-1} \left(1 - \frac{j}{n}\right) $$

13.Agora considere a expressão análoga para $a_{n+1}$, obtida substituindo $n$ por $n+1$ em toda a expressão. Duas coisas acontecem: o limite superior do somatório aumenta em uma unidade, acrescentando um novo termo positivo, e cada fator existente $\left(1 - \frac{j}{n}\right)$ é substituído por $\left(1 - \frac{j}{n+1}\right)$, que é estritamente maior, já que a quantidade subtraída diminui.

14.Cada termo do somatório para $a_{n+1}$ é, portanto, estritamente maior que o termo correspondente no somatório para $a_n$, e o próprio somatório contém um termo positivo adicional. Segue que $a_{n+1} > a_n$ para todo $n \in \mathbb{N}$, de modo que a sequência é estritamente crescente.

## Demonstrando a limitação da sequência

15.Resta mostrar que a sequência é limitada. Como $a_1 = 2$ e a sequência é estritamente crescente, temos $a_n > 2$ para todo $n \geq 1$. Basta, portanto, estabelecer uma cota superior. Afirmamos que $a_n < 3$ para todo $n \in \mathbb{N}$.

16.Partindo da expansão obtida na seção anterior, e observando que cada fator $\left(1 - \frac{j}{n}\right)$ é no máximo 1, obtemos a seguinte estimativa:

$$ a_n = \sum_{k=0}^{n} \frac{1}{k!} \prod_{j=0}^{k-1} \left(1 - \frac{j}{n}\right) < \sum_{k=0}^{n} \frac{1}{k!} $$

17.Para limitar esse somatório superiormente, usamos a desigualdade $k! \geq 2^{k-1}$, que vale para todo $k \geq 1$ e decorre do fato de que cada um dos $k-1$ fatores em $2 \cdot 3 \cdots k$ é pelo menos 2. Isso fornece:

$$ \sum_{k=0}^{n} \frac{1}{k!} \leq 1 + \sum_{k=1}^{n} \frac{1}{2^{k-1}} = 1 + \sum_{k=0}^{n-1} \frac{1}{2^k} $$

18.O somatório à direita é uma soma parcial de uma [série geométrica](<../geometric-series/>) de razão $\frac{1}{2}$. Seu valor é:

$$ \sum_{k=0}^{n-1} \frac{1}{2^k} = 2\left(1 - \frac{1}{2^n}\right) < 2 $$

19.Combinando essas estimativas, concluímos que $a_n < 1 + 2 = 3$ para todo $n \in \mathbb{N}$. Juntamente com a cota inferior $a_n > 2$, isso confirma que a sequência é limitada.

## Conexão com a definição de $e$ por série

20.A prova da limitação revela algo mais do que uma mera estimativa superior. A quantidade:

$$\sum_{k=0}^{n} \frac{1}{k!}$$

21.que aparece como cota superior para $a_n$ é ela própria uma soma parcial da série:

$$ \sum_{k=0}^{\infty} \frac{1}{k!} = 1 + 1 + \frac{1}{2!} + \frac{1}{3!} + \cdots $$

22.Essa série converge, e sua soma é exatamente $e$. De fato, a identidade a seguir mostra que as duas definições são equivalentes:

$$ e = \lim_{n \to \infty} \left(1 + \frac{1}{n}\right)^n = \sum_{k=0}^{\infty} \frac{1}{k!} $$

23.A representação em série, que surge da expansão de Taylor da função exponencial, converge consideravelmente mais rápido que a sequência $\\{a_n\\}$ e fornece uma rota mais eficiente para calcular aproximações decimais de $e$.

O Gráfico

Conceito

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Intermediário

3

Requer

0

Habilita

Os seguintes conceitos, [Teorema Binomial](https://algebrica.org/binomial-theorem/), [Série Geométrica](https://algebrica.org/geometric-series/), [Sequências](https://algebrica.org/sequences/), são exigidos como pré-requisitos para este verbete.
