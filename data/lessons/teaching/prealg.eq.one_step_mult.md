> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Resolvendo Equações de Um Passo

Na seção anterior, aprendemos como verificar se um determinado número é ou não solução de uma equação. Mas o número a ser verificado sempre nos era dado. Nesta seção, começamos a aprender como encontrar a(s) solução(ões) por conta própria.

## Imagine Preenchendo as Lacunas

Vamos começar com uma situação simples — tão simples que você talvez nem precise de álgebra, mas o exemplo serve como aquecimento.

**Exemplo**

Um número mais 2 é 6. Qual é esse número?

Você pode estar tão familiarizado com a aritmética que já sabe a resposta. A abordagem *algébrica* é traduzir "Um número mais 2 é 6" em uma equação:

$$
 x+2=6 
$$

onde $x$ é o número que estamos tentando encontrar. Como encontramos o valor de $x$ que torna a equação verdadeira?

Uma opção válida é *imaginar* qual número você poderia colocar no lugar de $x$ que resultaria em uma equação verdadeira.

- O 0 funcionaria? Não, pois isso significaria $0+2=6$, o que é falso.
- O 17 funcionaria? Não, pois isso significaria $17+2=6$, o que é falso.
- O 4 funcionaria? Sim, porque $4+2=6$ é uma equação verdadeira.

Então uma solução para a equação é 4. Nenhum outro número pode ser solução, porque quando você soma 2 a algo menor que 4, o resultado é menor que 6. E quando você soma 2 a algo maior que 4, o resultado é maior que 6.

Essa abordagem ("imaginar" qual número funciona na equação) pode funcionar para você resolver equações *muito básicas*. Não vai funcionar em geral com equações mais complicadas. E então passamos a uma abordagem mais sistemática que você pode usar o tempo todo.

## O Princípio Básico da Álgebra

Vamos revisitar o exemplo anterior, mas pensando nele de forma diferente.

**Exemplo**

Se um número mais 2 é 6, qual é o número?

Se um número *mais* 2 é igual a 6, então o número é um pouco menor que 6. Devemos conseguir *subtrair* 2 de 6 para obter esse número desconhecido. (Estamos usando a operação *oposta* à adição, que é a subtração.)

*Some 2 ao número misterioso para obter 6, ou subtraia 2 de 6 para obter o número misterioso*

Fazendo essa subtração: $6-2=4$.

Vamos tentar essa estratégia com outro exemplo.

**Exemplo**

Se um número *menos* 2 é igual a 6, qual é esse número? O número misterioso deve ser um pouco maior que 6. O oposto da subtração é a adição, então se *somarmos* 2 a 6 encontraremos o número desconhecido. Assim, o número desconhecido é $6+2=8$.

Essa estratégia funciona com multiplicação e divisão?

**Exemplo**

Se um número multiplicado por 2 dá 6, qual é esse número? O número misterioso é pequeno, já que é multiplicado por 2 para dar 6. Se *dividirmos* 6 por 2, encontraremos o número desconhecido. Observe que a divisão é a ação oposta da multiplicação.

*Multiplique o número misterioso por 2 para obter 6, ou divida 6 por 2 para obter o número misterioso*

Então o número desconhecido é $\frac{6}{2}=3$.

**Exemplo**

Se um número dividido por 2 é igual a 6, qual é o número? Devemos estar partindo de um número maior, já que cortá-lo pela metade dá 6. Se *multiplicarmos* 6 por 2 (porque multiplicar é o oposto de dividir), então encontramos que o número desconhecido é $6\cdot2=12$.

Esses exemplos exploram um princípio importante para resolver uma equação — aplicar uma operação aritmética oposta. Podemos revisitar o exemplo anterior e aplicar essa estratégia com mais cuidado e intencionalidade. Se um número mais 2 é 6, qual é o número? Usaremos $x$ para representar o número desconhecido. A pergunta se traduz na equação matemática

$$
 x+2=6 
$$

. Imagine o sinal de igual como o meio de uma balança equilibrada. O lado esquerdo tem um tijolo rotulado "$x$ lb" junto com 2 tijolos de meio quilo. Então o peso total à esquerda é $x+2$. O lado direito tem 6 tijolos de meio quilo. A figura (lado esquerdo) mostra a balança.

*Balança representando $x+2=6$, e a solução após retirar 2 de cada lado*

Para encontrar o peso do tijolo desconhecido, podemos retirar 2 tijolos de meio quilo de *cada* lado da balança e isso manterá a balança equilibrada. A figura (lado direito) mostra a solução.

Uma equação é como uma balança equilibrada: os dois lados da equação são iguais, e os dois lados da balança equilibrada têm peso igual. Assim como podemos retirar 2 lb de cada lado de uma balança equilibrada, podemos subtrair 2 de cada lado de uma equação. Em vez de desenhar duas figuras de balanças, podemos usar símbolos algébricos e resolver a equação $x+2=6$ da seguinte forma:

$$
\begin{aligned}x+2&=6&&\text{como uma balança equilibrada} \\ x+2\subtractright{2}&=6\subtractright{2}&&\text{remova a mesma quantidade de cada lado} \\ x&=4&&\text{ainda equilibrada; agora ela diz diretamente a solução}\end{aligned}
$$

Cada linha da álgebra acima mostra o que chamamos de *equação equivalente*. Cada uma dessas equações é "algebricamente equivalente" à que veio antes, ou seja, tem exatamente a(s) mesma(s) solução(ões). A equação equivalente final $x=4$ nos diz diretamente que a solução da equação é 4.

Em teoria, poderia haver mais de uma solução para a equação (embora não seja o caso desta equação). Então, conceitualmente, existe uma *coleção* de soluções para qualquer equação dada. Chamamos essa coleção de *conjunto solução*. Qualquer conjunto de números que tenha apenas um ou poucos números é escrito usando chaves. Neste caso, o conjunto solução é $\{4\}$. Usar chaves para envolver uma coleção de números listados é chamado de *notação de conjunto*, que não deve ser confundida com a notação de construção de conjunto da seção anterior.

Aprendemos que podemos somar ou subtrair o mesmo número em cada lado do sinal de igual, assim como podemos adicionar ou remover a mesma quantidade de peso em uma balança equilibrada. Podemos multiplicar e dividir pelo mesmo número em cada lado do sinal de igual? Vamos olhar o exemplo anterior novamente: Se um número vezes 2 é 6, qual é o número? Outra balança pode ajudar a visualizar isso.

*Balança representando $2x=6$, e a solução após retirar metade de cada lado*

No início, a balança está equilibrada. Se cortarmos o peso pela metade em ambos os lados, ela ainda deve permanecer equilibrada. Podemos ver pela balança que $x=3$ está correto.

Remover metade do peso de cada lado da balança é como dividir ambos os lados de uma equação por 2:

$$
\begin{aligned}2x&=6 \\ \divideunder{2x}{2}&=\divideunder{6}{2} \\ x&=3\end{aligned}
$$

A equação equivalente neste exemplo é $x=3$, que nos diz que a solução da equação é 3 e o conjunto solução é $\{3\}$.

**Observação**

Note que quando dividimos cada lado de uma equação por um número, usamos uma barra de fração, não um símbolo de divisão. A equação $\divideunder{2x}{2}=\divideunder{6}{2}$ poderia ser escrita como $2x\divideright{2}=6\divideright{2}$, mas a álgebra tende a evitar o uso do símbolo $\div$. Em parte, isso ocorre porque, ao escrever à mão, ele pode ser confundido com um sinal de subtração.

Da mesma forma, podemos multiplicar cada lado de uma equação por 2 se isso for útil, e isso manterá a balança equilibrada. Podemos resumir essas propriedades.

**Fato**

Propriedades das Equações Equivalentes

Se temos uma equação $\text{Esquerda}=\text{Direita}$, podemos fazer o seguinte para obter uma equação equivalente.

$$
\text{Esquerda}\addright{c}=\text{Direita}\addright{c}
$$

(somar o mesmo número a cada lado)

$$
\text{Esquerda}\subtractright{c}=\text{Direita}\subtractright{c}
$$

(subtrair o mesmo número de cada lado)

$$
\text{(Esquerda)}\multiplyright{c}=\text{(Direita)}\multiplyright{c}
$$

(multiplicar cada lado da equação pelo mesmo número *não nulo*)

$$
\displaystyle\divideunder{\text{Esquerda}}{c}=\divideunder{\text{Direita}}{c}
$$

(dividir cada lado da equação pelo mesmo número *não nulo*)

## Resolvendo Equações de Um Passo e Declarando Conjuntos Solução

Observe que quando resolvemos equações na subseção anterior, a equação final ficou como $x=\text{número}$, onde a variável $x$ fica sozinha em um lado do sinal de igual. O objetivo de resolver qualquer equação é *isolar a variável* dessa mesma maneira.

Juntando as duas estratégias (aplicar a operação oposta e equilibrar equações como uma balança) que acabamos de explorar, resumimos como resolver uma equação linear de um passo.

Passos para Resolver Equações Lineares Simples (de Um Passo)



Vamos ver alguns exemplos.

**Exemplo**

Resolva para $y$ na equação $7+y=3$.

Para isolar $y$, precisamos remover 7 do lado esquerdo. Como 7 está sendo *somado* a $y$, precisamos *subtrair* 7 de cada lado da equação.

$$
\begin{aligned}7+y&=3 \\ 7+y\subtractright{7}&=3\subtractright{7} \\ y&=-4\end{aligned}
$$

Devemos verificar a solução. Para isso, substitua $-4$ no lugar de $y$ na equação original:

$$
\begin{aligned}7+y&=3 \\ 7+(\substitute{-4})&\wonder{=}3 \\ 3&\confirm{=}3\end{aligned}
$$

A solução $-4$ está verificada, e o conjunto solução é $\{-4\}$.

**Exercício**

**Exercício**

Observe que ao resolver a equação no exercício anterior encontramos $-3=a$, e não nos preocupamos em escrever o contrário como $a=-3$. O que realmente importa é que terminamos com uma declaração clara do conjunto solução, que era $\{-3\}$.

**Exemplo**

A fórmula para a circunferência de um círculo é $c=\pi d$, onde $c$ representa a circunferência, $d$ representa o diâmetro, e $\pi$ é uma constante com o valor de $3,1415926\ldots$.

Se a circunferência de um círculo é $12\pi\,\text{m}$, encontre o diâmetro do círculo.

A circunferência é dada como $12\pi$ metros, então substituiremos $c$ na fórmula por $12\pi$, obtendo a equação $12\pi=\pi d$. Agora resolveremos para $d$:

$$
\begin{aligned}12\pi&=\pi d \\ \divideunder{12\pi}{\pi}&=\divideunder{\pi d}{\pi} \\ 12&=d\end{aligned}
$$

Devemos verificar a solução substituindo 12 no lugar de $d$ na equação original:

$$
\begin{aligned}12\pi&=\pi d \\ 12\pi&\wonder{=}\pi \substitute{(12)} \\ 12\pi&\confirm{=}12\pi\end{aligned}
$$

Isso confere, então o diâmetro do círculo é $12\,\text{m}$.

**Exercício**

Os exemplos até agora resolveram uma equação desfazendo adição, subtração, multiplicação ou divisão. Há uma última ação aritmética que vamos investigar como desfazer: a *negação*. A negação ocorre quando você aplica o sinal negativo a um número. Desfazer a negação é simples: basta negar novamente. Por exemplo, $-(-42)=42$.

**Exemplo**

Resolva a equação $-b=2$ para $b$.

Nossa variável $b$ ainda não está isolada por causa do sinal negativo na frente. Para lidar com esse sinal negativo, podemos "negar" cada lado:

$$
\begin{aligned}-b&=2 \\ \negate{-b}&=\negate{2} \\ b&=-2\end{aligned}
$$

Removemos o sinal negativo de $-b$ negando ambos os lados, e podemos ver que o conjunto solução é $\{-2\}$.

Uma alternativa é pensar no sinal negativo original como uma multiplicação por $-1$. Nesse caso, dividir cada lado por $-1$ isolará $b$ com sucesso.

$$
\begin{aligned}-b&=2 \\ -1\cdot b&=2 \\ \divideunder{-1\cdot b}{-1}&=\divideunder{2}{-1} \\ b&=-2\end{aligned}
$$

Outra alternativa é reconhecer que multiplicar cada lado por $-1$ também cancelará esse sinal negativo indesejado.

$$
\begin{aligned}-b&=2 \\ \multiplyleft{-1}(-b)&=\multiplyleft{-1}(2) \\ b&=-2\end{aligned}
$$

Recomenda-se que você revise essas três abordagens para desfazer a negação, escolha o método de que gosta e o use de forma consistente.

Devemos verificar a solução substituindo $-2$ no lugar de $b$ na equação original:

$$
\begin{aligned}-b&=2 \\ -(\substitute{-2})&\confirm{=}2\end{aligned}
$$

A solução $-2$ está verificada, e o conjunto solução é $\{-2\}$.

## Equações com Frações

Quando uma equação tem frações, resolvê-la usa os mesmos princípios. É claro que você pode precisar usar aritmética de frações. Além disso, você pode fazer bom uso do inverso de uma fração, como descrito no exemplo anterior.

**Exemplo**

Resolva a equação $\frac{2}{3}+g=\frac{1}{2}$ para $g$.

Como $\frac23$ está somado a $g$, subtrairemos $\frac23$ de cada lado.

$$
\begin{aligned}\frac{2}{3}+g&=\frac{1}{2} \\ \frac{2}{3}+g\subtractright{\frac{2}{3}}&=\frac{1}{2}\subtractright{\frac{2}{3}} \\ g&=\highlight{\frac{3}{6}}-\highlight{\frac{4}{6}} \\ g&=-\frac{1}{6}\end{aligned}
$$

Devemos verificar a solução substituindo $-\frac{1}{6}$ no lugar de $g$:

$$
\begin{aligned}\frac{2}{3}+g&=\frac{1}{2} \\ \frac{2}{3}+\left(\substitute{-\frac{1}{6}}\right)&\wonder{=}\frac{1}{2} \\ \frac{4}{6}+\left(-\frac{1}{6}\right)&\wonder{=}\frac{1}{2} \\ \frac{3}{6}&\confirm{=}\frac{1}{2}\end{aligned}
$$

A solução $-\frac{1}{6}$ está verificada, e o conjunto solução é $\left\{-\frac{1}{6}\right\}$.

**Exercício**

Quando a variável em uma equação é multiplicada por uma fração, você pode usar o inverso dessa fração para ajudar a resolver a equação. O *inverso* de uma fração é a fração que você obtém trocando o numerador e o denominador. Por exemplo, o inverso de $\frac{2}{3}$ é $\frac{3}{2}$.

Um inverso é útil porque, quando uma fração é multiplicada pelo seu inverso, o resultado é 1. Por exemplo, $\frac{2}{3}\cdot\frac{3}{2}=1$. Isso nos ajuda a remover uma fração quando ela está multiplicando a variável.

**Exemplo**

Resolva a equação $\frac{5}{8}d=7$ para $d$.

Nossa variável $d$ está multiplicada pela fração $\frac{5}{8}$. Embora *pudéssemos* dividir cada lado por $\frac{5}{8}$, isso levaria a uma equação confusa de quatro níveis: $\frac{\frac{5}{8}d}{\frac{5}{8}}=\frac{7}{\frac{5}{8}}$. Para evitar isso, podemos simplesmente *multiplicar* cada lado pelo inverso de $\frac{5}{8}$.

$$
\begin{aligned}\frac{5}{8}d&=7 \\ \multiplyleft{\frac{8}{5}}\frac{5}{8}d&=\multiplyleft{\frac{8}{5}}7 \\ 1d&=\frac{8}{5}\cdot\highlight{\frac{7}{1}} \\ d&=\frac{56}{5}\end{aligned}
$$

Devemos verificar a solução substituindo $\frac{56}{5}$ no lugar de $d$:

$$
\begin{aligned}\frac{5}{8}\substitute{\left(\frac{56}{5}\right)}&\wonder{=}7 \\ \frac{\cancel{5}}{8}\left(\frac{56}{\cancel{5}}\right)&\wonder{=}7 \\ \frac{1}{\cancel{8}}\left(\frac{\cancelto{7}{56}}{1}\right)&\wonder{=}7 \\ \frac{7}{1}&\confirm{=}7\end{aligned}
$$

A solução $\frac{56}{5}$ está verificada, e o conjunto solução é $\left\{\frac{56}{5}\right\}$.

**Exercício**

Às vezes a variável está no numerador de uma fração, como em $\frac{3x}{4}$. Isso é, na verdade, o mesmo que $\frac{3}{4}x$. De qualquer forma, $x$ é multiplicado por 3 e dividido por 4. Então esta é outra situação em que o inverso de uma fração pode ajudar.

**Exemplo**

Resolva a equação $\frac{3x}{4}=10$ para $x$.

Podemos multiplicar cada lado por $\frac{4}{3}$ e isso isolará $x$:

$$
\begin{aligned}\frac{3x}{4}&=10 \\ \multiplyleft{\frac{4}{3}}\left(\frac{3x}{4}\right)&=\multiplyleft{\frac{4}{3}}(10) \\ \frac{4}{\cancel{3}}\left(\frac{\cancel{3}x}{4}\right)&=\frac{4}{3}\left(\highlight{\frac{10}{1}}\right) \\ \frac{\cancel{4}}{1}\left(\frac{x}{\cancel{4}}\right)&=\frac{40}{3} \\ x&=\frac{40}{3}\end{aligned}
$$

Devemos verificar a solução substituindo $\frac{40}{3}$ no lugar de $x$ na equação original:

$$
\begin{aligned}\frac{3x}{4}&=10 \\ \frac{3\left(\substitute{\frac{40}{3}}\right)}{4}&\wonder{=}10 \\ \frac{40}{4}&\wonder{=}10 \\ 10&\confirm{=}10\end{aligned}
$$

A solução $\frac{40}{3}$ está verificada, e o conjunto solução é $\left\{\frac{40}{3}\right\}$.

**Exercício**

##

**Exercício**

Se você imaginar a equação $2x+3=11$ como uma balança com tijolos em cada lado, quantos tijolos você imagina que estão no lado esquerdo? Quantos *tipos* de tijolo você imagina que estão no lado esquerdo?

**Exercício**

Qual é a operação oposta de multiplicar por um número negativo?

**Exercício**

Cada vez que você resolve uma equação algébrica, há algo que você deveria ter o hábito de fazer no final. Descreva essa coisa que você deveria fazer.

##
