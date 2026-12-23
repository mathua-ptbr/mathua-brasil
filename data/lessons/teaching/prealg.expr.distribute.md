> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Propriedades algébricas e simplificação de expressões

Se temos duas maçãs e *depois* acrescentamos mais três, ficamos com cinco maçãs. Esse resultado é o mesmo que se tivéssemos começado com três maçãs e *depois* acrescentado mais duas. Essa é uma característica dos números e da aritmética que vamos formalizar nesta seção, junto com algumas outras características. Entendê-las bem nos ajudará a resolver mais equações adiante.

## Identidades e inversos

Começamos com algumas definições. O número 0 é chamado de *elemento neutro da adição*. Ele tem esse nome porque somar 0 a um número não muda a "identidade" desse número. Se você estivesse jogando um "jogo" em que precisasse somar algo a $x$, mas não quisesse mudar o valor, então você somaria 0:

$$
 x+0=x 
$$

Somar o elemento neutro da adição a um número não muda esse número.

Se a soma de dois números é o elemento neutro da adição (0), então esses dois números são chamados de *inversos aditivos* um do outro. Imagine jogar um jogo em que você tem um número como 2 e precisa somar algo a ele para obter 0. Você somaria $-2$:

$$
 2+(-2)=0 
$$

Também funciona ao contrário quando se começa com um número negativo. Agora imagine começar com $-3$ e precisar somar algo a ele para obter 0. Você somaria 3:

$$
 -3+3=0 
$$

O inverso aditivo de um número é esse mesmo número com o sinal oposto. E o que torna esse par de números especial é que eles somam 0.

Temos também o número especial 1, que é o *elemento neutro da multiplicação*. A característica especial destacada é que, quando você multiplica um número por 1, isso não muda a "identidade" desse número. Mais uma vez, imagine que você está jogando um jogo em que sua tarefa é multiplicar $x$ por algo, mas você na verdade não quer mudar o valor do número. Então você multiplicaria por 1:

$$
 x\cdot1=x 
$$

Se o produto de dois números é o elemento neutro da multiplicação (1), então esses dois números são chamados de *inversos multiplicativos* um do outro. Estrategicamente, por quanto você multiplicaria 2 para obter 1? Você poderia usar a fração $\frac12$:

$$
 2\cdot\frac12=1 
$$

Ou, e se você começasse com um número mais "complicado", como $-\frac{2}{3}$? Por quanto você poderia multiplicá-lo para obter 1? Usaríamos $-\frac{3}{2}$ para que os sinais negativos se cancelem, e o produto seria $\frac{6}{6}$, que se reduz a 1:

$$
 -\frac{2}{3}\cdot\left(-\frac{3}{2}\right)=1 
$$

Observe o que acontece com o numerador e o denominador trocando de lugar. O inverso multiplicativo de um número também é chamado de seu *inverso (recíproco)*.

**Exercício**

Associação de vocabulário

Associe cada conceito ao termo de vocabulário correspondente.

**Exercício**

Associação de identidades e inversos

Associe cada descrição de um número à esquerda com um número à direita.

## Propriedades algébricas

### Propriedade comutativa

Para encontrar a área de um retângulo, multiplique o comprimento pela largura. O resultado muda se multiplicarmos a largura pelo comprimento?

*Retângulos horizontais e verticais*

Podemos ver que $3\cdot4=4\cdot3$. Se escrevermos o comprimento de um retângulo como $\ell$ e a largura como $w$, podemos escrever $\ell w=w\ell$. O fato de podermos inverter a ordem da multiplicação é conhecido como *propriedade comutativa da multiplicação*. Há uma propriedade semelhante para a adição, que você pode ver na equação $1+2=2+1$. Ela é chamada de *propriedade comutativa da adição*. No entanto, a subtração e a divisão não têm a propriedade comutativa, porque, por exemplo, $2-1\ne1-2$ e $\frac{4}{2}\ne\frac{2}{4}$.

### Propriedade associativa

Em vez de um retângulo, considere um prisma retangular 3D com profundidade $d=3\,\text{cm}$, largura $w=4\,\text{cm}$ e altura $h=2\,\text{cm}$. Para calcular o volume desse prisma, multiplicamos a profundidade, a largura e a altura entre si. Na figura a seguir, no lado esquerdo, multiplicamos primeiro a largura e a profundidade e, em seguida, multiplicamos pela altura. No lado direito, multiplicamos primeiro a largura e a altura e, em seguida, multiplicamos pela profundidade. De qualquer forma, o resultado final é o mesmo.

O que isso nos mostra é que $(dw)h=d(wh)$. Não mudamos a ordem em que as três variáveis são *escritas* da esquerda para a direita, mas estamos fazendo a multiplicação propriamente dita em uma ordem diferente. A ordem das operações exige que a multiplicação dentro dos parênteses aconteça primeiro. Essa característica dos números é conhecida como *propriedade associativa da multiplicação*. Há uma propriedade semelhante para a adição, que você pode ver na equação $(1+2)+3=1+(2+3)$. Observe novamente que a ordem da esquerda para a direita em que os números são escritos é a mesma dos dois lados. Mas os símbolos de agrupamento fazem com que a adição seja feita, na prática, em uma ordem diferente. Essa propriedade é chamada de *propriedade associativa da adição*. A subtração e a divisão não têm propriedade associativa, porque, por exemplo, $(3-2)-1\ne3-(2-1)$ e $(2\div2)\div2\neq2\div(2\div2)$.

### Propriedade distributiva

A última propriedade que vamos explorar é chamada de *propriedade distributiva*, que envolve tanto a multiplicação quanto a adição (ou a subtração). Para entender essa propriedade, considere o que acontece se pegarmos 3 sacolas, e cada sacola contiver uma maçã e uma pera. Temos a mesma quantidade total de frutas que se tivéssemos pegado uma sacola com 3 maçãs e outra sacola com 3 peras. Algebricamente:

$$
\begin{aligned}&\text{3 sacolas, cada uma com 1 maçã e 1 pera}&&3(a+p) \\ &=(\text{sacola com 3 maçãs})+(\text{sacola com 3 peras})&&=3a+3p\end{aligned}
$$

Ajuda pensar nisso como "distribuir" o 3 para o $a$ e o $p$.

A propriedade distributiva também funciona com a multiplicação do outro lado e com a subtração:

$$
 (a+p)\cdot3 =a\cdot3+p\cdot3\qquad 3(a-p)=3a-3p\qquad (a-p)\cdot3 =a\cdot3-p\cdot3 
$$

embora a metáfora das maçãs e peras possa ser mais difícil de entender.

E a propriedade distributiva também funciona com a divisão, quando há apenas um termo no denominador:

$$
 \frac{a+p}{3}=\frac{a}{3}+\frac{p}{3} 
$$

### Resumo das propriedades algébricas

Propriedades algébricas

- $a\cdot b=b\cdot a$
- $a\cdot(b\cdot c)=(a\cdot b)\cdot c$
- $a+b=b+a$
- $a+(b+c)=(a+b)+c$
- $$
\begin{aligned} a(b+c) &=ab+ac&\qquad a(b-c) &= ab-ac\\ (b+c)a &=ba+ca&\qquad (b-c)a &=ba-ca\\ \frac{b+c}{a} &=\frac{b}{a}+\frac{c}{a}&\qquad\frac{b-c}{a} &=\frac{b}{a}-\frac{c}{a}\\ \end{aligned}
$$

  (As duas últimas versões exigem $a\neq0$.)

Pratique essas propriedades nos exercícios a seguir.

**Exercício**

Associação de vocabulário

Associe cada conceito ao termo de vocabulário correspondente.

**Exercício**

Associação de propriedades a exemplos

Associe cada propriedade algébrica a um exemplo.

**Exercício**

Use a propriedade comutativa da multiplicação para escrever uma expressão equivalente a .

Solução

Use a propriedade associativa da multiplicação para escrever uma expressão equivalente a .

Solução

Use a propriedade comutativa da adição para escrever uma expressão equivalente a .

Solução

Use a propriedade associativa da adição para escrever uma expressão equivalente a .

Solução

Use a propriedade distributiva para escrever uma expressão equivalente a  que não tenha símbolos de agrupamento.

Solução

## Aplicando as propriedades comutativa, associativa e distributiva

Uma das formas como usamos as propriedades comutativa, associativa e distributiva é para simplificar expressões algébricas.

### Termos semelhantes

Por exemplo, a maneira como tratamos os termos semelhantes (veja a seção ) é, na verdade, colocar essas propriedades algébricas em prática. Reduzimos termos semelhantes quando pegamos uma expressão como $2a+3a$ e escrevemos o resultado como $5a$. O processo formal detalhado na verdade é assim:

$$
\begin{aligned}2a+3a &= (2+3)a &&\text{propriedade distributiva} \\ &=5a&&\text{faça a adição}\end{aligned}
$$

Portanto, reduzir termos semelhantes é, na verdade, usar a propriedade distributiva. Na prática, é melhor para você fazer isso pelo caminho rápido. Mas você pode ampliar sua compreensão e apreciação da álgebra se perceber como os passos acima decompõem as coisas com uma propriedade algébrica oficial de cada vez.

**Exercício**

$6c+12c-5c$

Solução

$-5q^2-3q^2$

Solução

$x-5y+4x$

Solução

$2x-3y+4z$

Solução

A expressão $2x-3y+4z$ não pode ser simplificada, pois não há termos semelhantes.

### Somando expressões

Considere somar uma expressão como $4x+5$ a uma expressão como $3x+7$:

$$
 (4x+5)+(3x+7) 
$$

Podemos simplificar isso? É ótimo se você já percebe que os parênteses, nesse caso, podem ser removidos sem que isso mude o resultado:

$$
 4x+5+3x+7 
$$

E então, usando o que você sabe sobre termos semelhantes, você poderia concluir que isso é $7x+12$.

Vários passos descritos acima estão "varrendo a sujeira para debaixo do tapete", fazendo vários passos de uma vez sem realmente justificar por que isso é válido. Por que exatamente é aceitável simplesmente ignorar aqueles parênteses? Por que é aceitável somar $4x$ e $3x$ quando eles estão separados pelo 5 no meio? Com as propriedades algébricas, podemos justificar de forma clara por que $(4x+5)+(3x+7)$ se simplifica para $7x+12$, explicando um passo de cada vez.

$$
\begin{aligned}&\highlight{(4x+5)}+\Big(\highlight{3x}+\highlight{7}\Big) \\ &=\Big((4x+5)+3x\Big)+7 \\ &=(\highlight{(}4x+5\highlight{)}+3x)+7 \\ &=(4x+(5+3x))+7 \\ &=(4x+(\highlight{5}+\highlight{3x}))+7 \\ &=(4x+(3x+5))+7 \\ &=(4x+\highlight{(}3x+5\highlight{)})+7 \\ &=((4x+3x)+5)+7 \\ &=(\highlight{(4x+3x)}+\highlight{5})+\highlight{7} \\ &=(4x+3x)+(5+7) \\ &=\highlight{(4x+3x)}+(5+7) \\ &=(4+3)x+(5+7) \\ &=7x+12\end{aligned}
$$

Foi bastante coisa! Por isso vale repetir que é bom se você conseguir simplificar mais rapidamente $(4x+5)+(3x+7)$ para $7x+12$. O que foi mostrado acima demonstra como as propriedades algébricas, uma de cada vez, realmente justificam e validam essa simplificação.

**Exercício**

$(2x+3)+(4x+5)$

Solução

$(-5x+3)+(4x-7)$

Solução

## O papel da ordem das operações

Ao simplificar uma expressão como $3+4(5x+7)$, precisamos respeitar a ordem das operações. Como os termos dentro dos parênteses não são semelhantes, não há nada a simplificar dentro dos parênteses. A próxima operação de maior prioridade é multiplicar o 4 por $(5x+7)$. Isso deve ser feito *antes* de qualquer coisa acontecer com aquele 3 lá na extremidade esquerda. É errado escrever $3+4(5x+7)=\highlight{7}(5x+7)$, porque isso significaria que tratamos a adição como tendo prioridade maior que a multiplicação. E isso simplesmente viola a ordem das operações padrão.

Portanto, a ordem das operações *sozinha* não é suficiente para simplificar essa expressão. Mas as propriedades algébricas nos permitem reorganizar as coisas para que possamos ser produtivos. Para simplificar $3+4(5x+7)$, observe que há um ponto em que podemos aplicar a propriedade distributiva:

$$
\begin{aligned}3+4(5x+7)&=3+\Big(4(5x)+4(7)\Big) \\ &=3+(20x+28) \\ &=3+(28+20x) \\ &=(3+28)+20x \\ &=31+20x\end{aligned}
$$

**Exercício**

Passos algébricos para simplificar uma expressão

Coloque os passos para simplificar $5+9(2-3x)$ na ordem correta. Use apenas uma propriedade algébrica ou operação aritmética em cada passo. É possível que você não deva usar todos os passos fornecidos aqui como opções.

**Exercício**

$4-(3x-9)$

Solução

$9x+2(-2x+3)$

Solução

$5(x-9)+4(x+4)$

Solução

##

**Exercício**

Por que o número 1 é chamado de "elemento neutro da multiplicação"?

**Exercício**

Considere a expressão $138+25+5$. De acordo com a ordem das operações, você deve somar da esquerda para a direita e começar somando $(138+25)+5$.

Qual propriedade da álgebra permite que você veja isso como igual a $138+(25+5)$? (Somar dessa forma provavelmente é mais fácil de fazer de cabeça.)

**Exercício**

Sempre que você reduz termos semelhantes, qual propriedade algébrica dos números você está usando?

##
