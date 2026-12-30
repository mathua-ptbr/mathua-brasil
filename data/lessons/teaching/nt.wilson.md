# Teorema de Wilson

**Teorema de Wilson:** Para um primo $p$,

$$(p-1)! \equiv -1 \pmod{p}$$

Reciprocamente, se $(n-1)! \equiv -1 \pmod{n}$ então $n$ é primo.

O teorema é uma descrição exata do fatorial módulo um primo, e é incomum por caracterizar os primos: toda outra congruência da teoria elementar dos números que vale para todos os primos também vale para alguns compostos, enquanto esta não vale para nenhum composto além de 4. O que ele não fornece é um teste prático. O lado esquerdo custa $p-2$ multiplicações, portanto é muito mais lento que a divisão por tentativa, e seu valor é teórico, não computacional.

## Fatorial Módulo um Primo

### O Argumento de Emparelhamento
Módulo um primo $p$, todo $a \in \{1,\dots,p-1\}$ tem um inverso único $a^{-1}$. Apenas 1 e $p-1$ são inversos de si mesmos. Todos os outros elementos se emparelham como $a\cdot a^{-1}\equiv1$, restando $(p-1)!\equiv1\cdot(p-1)\equiv-1$.

Os elementos inversos de si mesmos são as soluções de $a^2\equiv1\pmod p$, que se fatora como $(a-1)(a+1)\equiv0\pmod p$. Um primo não tem divisores de zero, logo $a\equiv1$ ou $a\equiv-1$: exatamente dois deles. Todo outro elemento de $\{2,\dots,p-2\}$ portanto fica em um par $\{a,a^{-1}\}$ de elementos distintos, e o produto sobre cada par é 1. O fatorial inteiro se reduz aos dois não emparelhados, e o produto deles é $-1$.

Vale a pena ler o argumento como uma afirmação de contagem, e não como uma afirmação algébrica. Ele diz que o produto das unidades módulo $p$ é $-1$, e explica por que o mesmo cálculo sobre um módulo composto pode dar outra coisa: ali, um elemento pode não ter inverso, e um elemento inverso de si mesmo não precisa satisfazer $a\equiv\pm1$.

### Recíproca
Se $n$ é composto e $n\neq4$, então $(n-1)!\equiv0\pmod{n}$. O caso $n=4$ dá $3!=6\equiv2\pmod4\neq-1$.

A demonstração é um argumento de fatoração. Um $n$ composto tem um divisor $a$ com $1<a<n$, e ou $n=ab$ com $1<b<n$, caso em que tanto $a$ quanto $b$ aparecem entre $1,\dots,n-1$ e seu produto $n$ divide o fatorial, ou a única fatoração é $n=a^2$. No caso do quadrado, $a$ e $2a$ são ambos no máximo $n-1$ assim que $a\ge3$, logo $a\cdot2a=2n$ divide o fatorial; quando $a=2$ o módulo é $n=4$ e o fatorial é $3!=6$, que é 2 e não $-1$.

Assim, o único módulo composto para o qual a congruência poderia valer é 4, e ela não vale: o teorema de Wilson é um teste exato em princípio. O que o torna inútil na prática é que um único teste custa $p$ multiplicações, enquanto cem rodadas de Miller-Rabin custam alguns milhares para um módulo do mesmo tamanho.

## Exemplo

Seja $p=5$: $(5-1)!=4!=24$. $24\div5=4$ com resto 4, e $4\equiv-1\pmod5$. Logo $24\equiv-1\pmod5$.

Seja $p=7$: $6!=720$. $720\div7=102$ com resto 6, e $6\equiv-1\pmod7$.

Para um primo maior, o emparelhamento é mais fácil de confiar do que a divisão. Tome $p=11$. Os pares são $2\leftrightarrow6$, $3\leftrightarrow4$, $5\leftrightarrow9$, $7\leftrightarrow8$, pois $2\cdot6=12\equiv1$, $3\cdot4=12\equiv1$, $5\cdot9=45\equiv1$ e $7\cdot8=56\equiv1$. Os elementos não emparelhados são 1 e 10, logo

$$10! \equiv 1\cdot(2\cdot6)\cdot(3\cdot4)\cdot(5\cdot9)\cdot(7\cdot8)\cdot10 \equiv 1\cdot1\cdot1\cdot1\cdot1\cdot10 \equiv -1 \pmod{11}.$$

O cálculo direto confirma: $10!=3628800=11\cdot329890+10$.

Um composto mostra a falha. Módulo 6 o fatorial é $5!=120\equiv0$, e módulo 10 é $9!=362880\equiv0$: ambos são 0 e não $-1$, porque os fatores do módulo já apareceram no produto.

## Aplicação

Wilson fornece um teste de primalidade (lento) e é usado para provar que $a^{p-1}\equiv1$ pode ser refinado para a estrutura fatorial.

Duas consequências são usadas em outros pontos deste domínio. A primeira é a congruência $(p-1)!\equiv-1\pmod p$ reescrita como $(p-2)!\equiv1\pmod p$, que transforma um fatorial em um inverso e aparece quando um coeficiente binomial é reduzido módulo um primo. A segunda é a generalização: o argumento de emparelhamento precisa apenas que os elementos sendo multiplicados sejam exatamente as unidades do anel, logo o produto das unidades módulo $n$ é $-1$ exatamente quando $n$ é 1, 2, 4, $p^k$ ou $2p^k$ para um primo ímpar $p$, e é 1 para todo outro módulo, o teorema de Gauss, do qual o teorema de Wilson é o caso $n=p$.

A razão pela qual a lista é curta é o número de unidades inversas de si mesmas. Cada par $\{a,a^{-1}\}$ contribui com 1, logo o produto é o produto das unidades inversas de si mesmas, e essas formam um subgrupo no qual todo elemento ao quadrado dá 1. Um grupo dessa forma tem 1, 2 ou mais elementos, e seu produto é o único elemento de ordem 2 apenas quando há exatamente um; quando não há nenhum, o produto é 1, e quando há vários, eles se cancelam em pares. Os módulos da lista são exatamente aqueles cujo grupo de unidades tem um único elemento de ordem 2.
