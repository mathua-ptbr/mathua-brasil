> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Ordem das Operações

Quando você escreve algo, é importante que as pessoas que leiam entendam o que você realmente quis dizer. Mas a linguagem pode ser ambígua. Se dissermos em português "dois vezes três ao quadrado", queremos dizer que:

- 2 é multiplicado por 3, e depois o resultado é elevado ao quadrado? Isso significaria que primeiro temos 6, e depois elevamos 6 ao quadrado para terminar com 36.
- Ou que 2 é multiplicado por "três ao quadrado"? Isso significaria que primeiro elevamos 3 ao quadrado para obter 9, e depois multiplicamos por 2 para terminar com 18.

Então isso faz diferença, e a frase em português "dois vezes três ao quadrado" é, no mínimo, ambígua.

A linguagem comum pode ser ambígua. Mas a matemática precisa ser inequívoca e significar a mesma coisa para todos que a leem. Por esse motivo, existem algumas regras que todos concordamos em seguir e que controlam o que uma expressão matemática realmente significa. Essas regras são chamadas de "ordem das operações", que revisamos aqui.

## Símbolos de agrupamento

Considere a expressão $2\cdot3^2$. Há duas operações matemáticas aqui: em algum momento duas coisas serão multiplicadas, e em algum momento algo será elevado a uma potência. O resultado depende de qual operação você decide fazer primeiro: se você multiplicar $2\cdot3$ e depois elevar o resultado ao quadrado, você termina com 36. Se você elevar 3 ao quadrado e depois multiplicar esse resultado por 2, você termina com 18. Então, se queremos que todas as pessoas em todos os lugares interpretem $2\cdot3^2$ da mesma forma, apenas *uma* dessas interpretações pode estar correta.

Uma ferramenta que temos para dizer claramente aos leitores qual coisa fazer primeiro é um par de símbolos de agrupamento, como parênteses e colchetes. Se você *pretende* fazer a multiplicação primeiro, então escrever $(2\cdot3)^2$ diz claramente ao seu leitor para fazer isso. E se você *pretende* executar a potência primeiro, então escrever $2\cdot\left(3^2\right)$ diz claramente ao seu leitor para fazer isso.

Para visualizar a diferença entre $2\cdot \left(3^2\right)$ ou $(2\cdot 3)^2$, considere estes canteiros de jardim:

*é elevado ao quadrado, depois dobrado: $2\cdot\left(3^2\right)$*

*&#x20;é dobrado, depois elevado ao quadrado: $(2\cdot3)^2$*

Se calcularmos $3^2$, temos a área de um dos pequenos canteiros quadrados à esquerda. Então, se dobrarmos isso, temos $2\cdot\left(3^2\right)$, a área de todo o canteiro da esquerda.

Mas se calcularmos $(2\cdot3)^2$, primeiro estamos dobrando 3. Assim, estamos obtendo a área de um canteiro quadrado grande cujos lados são duas vezes mais longos. Terminamos com a área de todo o canteiro da direita.

O ponto é que essas quantidades são diferentes.

**Exercício**

## Ordem das Operações

Se as expressões matemáticas usassem símbolos de agrupamento para toda operação aritmética, não precisaríamos da "ordem das operações". Alguns sistemas de computador funcionam assim, *exigindo* o uso de símbolos de agrupamento o tempo todo. Mas é mais comum permitir expressões matemáticas que não tenham símbolos de agrupamento em todos os lugares, como $5+3\cdot2$. A adição $5+3$ deve ser feita primeiro, ou a multiplicação $3\cdot2$ deve ser feita primeiro? Temos um conjunto de regras que o mundo concordou em seguir, conhecido como "ordem das operações". Elas nos dizem o que fazer primeiro.

A *ordem das operações* não é nada mais do que um acordo que todos fizemos para priorizar a realização de operações aritméticas em uma certa ordem.

Ordem das Operações

- Os símbolos de agrupamento "agrupam" a expressão dentro deles, e a aritmética dentro desse grupo precisa ser feita primeiro.
- Depois dos símbolos de agrupamento, a exponenciação tem a prioridade mais alta. Eleve coisas a potências antes de fazer qualquer outra aritmética.
- Depois de toda a exponenciação feita, comece a fazer multiplicação, divisão e negação. Essas coisas todas têm a mesma prioridade. Se houver mais de uma delas na sua expressão, faça essas coisas em ordem da esquerda para a direita, como você naturalmente leria a expressão.
- Depois de toda a outra aritmética feita, a adição e a subtração são tudo o que resta. Elas têm a mesma prioridade. Se houver mais de uma delas na sua expressão, faça essas coisas em ordem da esquerda para a direita, como você naturalmente leria a expressão.

Para ajudar a lembrar a ordem das operações, considere a sigla . Você pode usar recursos mnemônicos para ajudar a lembrar disso, como "Please Excuse My Dear Aunt Sally", "People Eat More Donuts After School", etc.

Vamos começar com alguns exemplos que invocam apenas algumas operações cada.

**Exemplo**

Use a ordem das operações para simplificar as seguintes expressões.

1. $10+2\cdot 3$. Com esta expressão, temos adição e multiplicação. A ordem das operações diz que a multiplicação tem prioridade mais alta, então faça isso primeiro:
   $$
   \begin{aligned}10+2\cdot 3& =10+2\cdot 3 \\ &=10+\highlight{6} \\ &=\highlight{16}\end{aligned}
   $$
2. $4+10\div 2 - 1$. De acordo com a ordem das operações, a primeira coisa a fazer é a divisão. Depois disso, aplicaremos a adição e a subtração trabalhando da esquerda para a direita:
   $$
   \begin{aligned}4+10\div2-1&=4+10\div2-1 \\ &=4+\highlight{5}-1 \\ &=\highlight{9}-1 \\ &=\highlight{8}\end{aligned}
   $$
3. $7-10+4$. Esta expressão tem *apenas* subtração e adição. Essas operações empatam em prioridade (mesmo que "A" venha antes de "S" em ). Então trabalhamos da esquerda para a direita para fazê-las:
   $$
   \begin{aligned}7-10+4&=7-10+4 \\ &=\highlight{-3}+4 \\ &=1\end{aligned}
   $$
4. $20\div 4\cdot 7$. Esta expressão tem apenas divisão e multiplicação. Novamente, temos duas operações que empatam em prioridade, então as fazemos em ordem da esquerda para a direita:
   $$
   \begin{aligned}20\div 4\cdot 5&=20\div 4 \cdot 5 \\ &=\highlight{5}\cdot5 \\ &=\highlight{25}\end{aligned}
   $$
5. $(6+7)^2$. Aqui temos adição dentro dos parênteses e um expoente 2 fora. Devemos fazer a aritmética dentro dos parênteses primeiro:
   $$
   \begin{aligned}(6+7)^2&= (6+7)^2 \\ &= \highlight{13}^2 \\ &= \highlight{169}\end{aligned}
   $$
6. $4(2)^3$. Esta expressão tem multiplicação e um expoente. Há parênteses, mas nenhuma operação dentro deles. Parênteses usados dessa forma servem apenas para deixar claro que o 4 e o 2 são números separados, e não devem ser confundidos com o número 42. A exponenciação tem a prioridade mais alta, então faremos essa parte primeiro, e depois multiplicamos:
   $$
   \begin{aligned}4(2)^3 &= 4(2)^3 \\ &= 4(\highlight{8}) \\ &= \highlight{32}\end{aligned}
   $$

**Observação**

Há várias maneiras diferentes de escrever a multiplicação. Podemos usar os símbolos $\cdot$, $\times$ e $*$ para significar multiplicação. Também podemos escrever duas coisas uma ao lado da outra sem nenhum símbolo entre elas para significar multiplicação. É o que acontece no Item , onde o 4 está escrito logo ao lado de $(2)^3$ sem nenhum símbolo entre eles.

Usar um símbolo para multiplicação é chamado de "multiplicação explícita", e não escrever nenhum símbolo é chamado de "multiplicação implícita". Neste livro-texto, a multiplicação explícita e a implícita têm a mesma prioridade na ordem das operações. No entanto, existem algumas convenções no mundo real em que a multiplicação implícita tem prioridade mais alta na ordem das operações do que a multiplicação explícita. Você pode ter visto memes com expressões como $6\div2(3)$ que brincam com o fato de o mundo real ter mais de uma convenção para a ordem das operações.

**Exercício**

Pratique com a ordem das operações

$5-3(7-4)^2={}$

Solução

$\phantom{5-3(7-4)^2}={}$

Solução

$\phantom{5-3(7-4)^2}={}$

Solução

$\phantom{5-3(7-4)^2}={}$

Solução

**Exercício**

**Exercício**

## Valor absoluto e agrupamento implícito

Símbolos de agrupamento são mais do que apenas parênteses e colchetes. Cada uma das seguintes operações *implica* algum agrupamento.



Cada um desses agrupamentos implícitos também pede que você faça algo depois que a aritmética interna é concluída. Talvez calcular o valor absoluto ou a raiz quadrada. Fazer a divisão, no caso de uma fração. Elevar algo a uma potência. Mas *antes* de fazer essas coisas, toda a aritmética *dentro* dos grupos deve ser resolvida.

**Exemplo**

Use a ordem das operações para simplificar as seguintes expressões.

1. $4-3\abs{5-7}$. As barras de valor absoluto agrupam o $5-7$, então devemos fazer essa subtração primeiro. Depois calculamos o valor absoluto e continuamos:
   $$
   \begin{aligned}4-3\abs{5-7} &= 4-3\abs{5-7} \\ &= 4-3\abs{\highlight{-2}} \\ &= 4-3(\highlight{2}) \\ &= 4-\highlight{6} \\ &= \highlight{-2}\end{aligned}
   $$
   Seria um erro subtrair $4-3$ primeiro, porque esse 3 está multiplicado por $\abs{5-7}$. Então subtrair $4-3$ violaria a ordem das operações.
2. $8-\sqrt{5^2-8\cdot 2}$. O radical está agrupando $5^2-8\cdot 2$, que deve ser simplificado primeiro. Depois calculamos a raiz quadrada e continuamos:
   $$
   \begin{aligned}8-\sqrt{5^2-8\cdot 2} &= 8-\sqrt{5^2-8\cdot 2} \\ &= 8-\sqrt{\highlight{25}-8\cdot 2} \\ &= 8-\sqrt{25-\highlight{16}} \\ &= 8-\sqrt{\highlight{9}} \\ &= 8-\highlight{3} \\ &= \highlight{5}\end{aligned}
   $$
3. $\dfrac{2^4+3\cdot 6}{5-18\div 2}$. Reconhecemos que a barra de fração está criando dois grupos. Devemos simplificar o numerador e o denominador separadamente de acordo com a ordem das operações, e prosseguir a partir daí:
   $$
   \begin{aligned}\frac{2^4+3\cdot 6}{5-18\div 2} &= \frac{2^4+3\cdot 6}{5-18\div 2} \\ &=\frac{\highlight{16}+3\cdot 6}{5-\highlight{9}} \\ &=\frac{16+\highlight{18}}{\highlight{-4}} \\ &=\frac{\highlight{34}}{-4} \\ &=-\frac{17}{2}\end{aligned}
   $$

**Exercício**

Agrupamento implícito

**Exercício**

## Entendendo $(-a)^m$ versus $-a^m$

Observamos na  ordem das operações  que usar o sinal de menos para negar um número tem a mesma prioridade que a multiplicação e a divisão.

Como você escreveria uma expressão matemática que pega o número $-4$ e o eleva ao quadrado? É correto escrever $-4^2$? E quanto a $(-4)^2$?

Essas expressões significam coisas muito diferentes. A segunda opção, $(-4)^2$, está elevando o número $-4$ ao quadrado. Os parênteses deixam isso claro. O resultado é 16.

A primeira expressão $-4^2$ é diferente. Há duas ações aqui: uma negação e uma exponenciação. De acordo com a ordem das operações, a exponenciação tem prioridade mais alta, então devemos fazer $4^2$ primeiro.

$$
\begin{aligned}-4^2&=-4^2 \\ &=-16\end{aligned}
$$

e isso não é o mesmo que $(-4)^2$, que é *positivo* 16.

**Atenção**

Números negativos elevados a potências

Você pode se ver precisando elevar um número negativo a uma potência e usando uma calculadora para fazer o trabalho por você. Se você não entender a questão descrita acima, poderá obter resultados incorretos.

- Digitar `-4^2` em uma calculadora ou computador resultará em $-16$.
- Digitar `(-4)^2` em uma calculadora ou computador resultará em 16.

Tente digitar essas expressões na sua própria calculadora.

**Exercício**

Negar e elevar a potências

$-3^4={}$ e $(-3)^4={}$

Solução

$-3^4=-81$ e $(-3)^4=81$

$-4^3={}$ e $(-4)^3={}$

Solução

$-4^3=-64$ e $(-4)^3=-64$

$-1.1^2={}$ e $(-1.1)^2={}$

Solução

$-1.1^2=-1,21$ e $(-1.1)^2=1,21$

Você pode notar no  exercício  que $-4^3$ e $(-4)^3$ têm cada um o mesmo resultado, $-64$. É verdade que os resultados são iguais, mas as duas expressões dizem coisas diferentes. Com $-4^3$, você eleva a uma potência primeiro, depois nega. Com $(-4)^3$, você nega primeiro, depois eleva a uma potência. É como dois caminhos diferentes que por acaso levam ao mesmo lugar, o que acontece às vezes.

##
