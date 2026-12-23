> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Resolvendo Equações Lineares com Várias Etapas

Resolvemos equações na seção em que era necessária apenas uma etapa para isolar a variável. Agora vamos trabalhar com equações que precisam de mais de uma etapa.

## Resolvendo Equações de Duas Etapas

**Exemplo**

Um tanque de água pode conter até 530 litros de água, mas começa com apenas 19 litros. Uma torneira é aberta, despejando 57 litros de água no tanque a cada minuto. Depois de quantos minutos o tanque estará cheio?

Você pode reconhecer que este é um cenário de "taxa" como exploramos na seção. Se você não percebeu isso, ainda pode explorar as informações dadas com uma tabela. Você pode encontrar um padrão que ajude a entender melhor a questão. (E mesmo que você não encontre um padrão, passar algum tempo pensando nessas quantidades ainda ajuda a entender melhor a questão.)

Cada minuto adicional de tempo nos dá 57 litros a mais de água. Então, após $t$ minutos, adicionamos "57 vezes $t$" litros de água aos 19 litros com que começamos. Assim, após $t$ minutos, temos $57t+19$ litros. Para descobrir quando o tanque estará cheio com 530 litros, podemos escrever a equação

$$
 57t+19=530 
$$

Esta é a mesma equação que obteríamos se aplicássemos a fórmula do modelo de taxa.

Para resolver isso, primeiro isolamos o termo com a variável, $57t$. Precisamos "remover" o 19 do lado esquerdo da equação. Podemos fazer isso de forma legal usando a propriedade aditiva da igualdade, subtraindo 19 de cada lado da equação. Uma vez que o termo com a variável esteja isolado, podemos eliminar seu coeficiente e resolver para $t$.

O processo completo é:

$$
\begin{aligned}57t+19&=530 \\ 57t+19\subtractright{19}&=530\subtractright{19} \\ 57t&=511 \\ \divideunder{57t}{57}&=\divideunder{511}{57} \\ t&=9\end{aligned}
$$

Devemos verificar esta possível solução substituindo 9 no lugar de $t$ na equação original:

$$
\begin{aligned}57t+19&=530 \\ 57(\substitute{9})+19&\wonder{=}530 \\ 513+19&\confirm{=}530\end{aligned}
$$

E a solução 9 está verificada.

Este problema tinha *contexto*. Não era simplesmente resolver uma equação. Ele vinha com uma história sobre um tanque enchendo com água. Então devemos relatar uma conclusão que use esse contexto. Algo como "O tanque estará cheio após 9 minutos."

Ao resolver a equação de duas etapas no exemplo, primeiro isolamos a expressão com a variável $57t$ e depois eliminamos o coeficiente 57 dividindo cada lado da equação por 57. Essas duas etapas são o coração da nossa abordagem para resolver equações lineares. Tente essas duas etapas no exercício a seguir.

**Exercício**

Na seção, havia o exemplo. Naquele exemplo, algumas informações de contexto nos permitiram montar uma equação, mas não tentamos resolvê-la. Agora podemos tentar resolvê-la.

**Exercício**

## Resolvendo Equações Lineares com Várias Etapas

Equações mais complicadas podem precisar de algumas etapas de preparação antes que possamos fazer as duas etapas importantes de isolar o termo com a variável e eliminar o coeficiente. Aqui está um guia geral de como o processo completo pode ser.

Etapas para Resolver Equações Lineares

**Exemplo**

Ahmed tem $$\$2500$$ em sua conta poupança e vai começar a economizar $$\$550$$ por mês. Julia tem $$\$4600$$ em sua conta poupança e vai começar a economizar $$\$250$$ por mês. Se essa situação continuar, quanto tempo levará para Ahmed alcançar Julia na poupança?

Ahmed economiza $$\$550$$ por mês, então ele pode economizar $550t$ dólares em $t$ meses. Com os $$\$2500$$ com que começou, após $t$ meses ele tem $550t + 2500$ dólares. Da mesma forma, após $t$ meses, Julia tem $250t + 4600$ dólares. Para descobrir quando essas duas contas terão a mesma quantidade de dinheiro, escrevemos a equação

$$
 550t + 2500 = 250t + 4600 
$$

Cada lado está simplificado, mas, diferentemente dos exemplos anteriores, temos a variável $t$ em *ambos* os lados da equação. Mas ainda podemos usar as propriedades da igualdade para ter apenas um termo com $t$. Podemos começar subtraindo $250t$ de cada lado.

$$
\begin{aligned}550t+2500&=250t+4600 \\ 550t+2500\subtractright{250t}&=250t+4600\subtractright{250t} \\ 300t+2500&=4600 \\ 300t+2500\subtractright{2500}&=4600\subtractright{2500} \\ 300t&=2100 \\ \divideunder{300t}{300}&=\divideunder{2100}{300} \\ t&=7\end{aligned}
$$

Verificando a solução 7:

$$
\begin{aligned}550t+2500&=250t+4600 \\ 550(\substitute{7})+2500&\wonder{=}250(\substitute{7})+4600 \\ 3850+2500&\wonder{=}1750+4600 \\ 6350&\confirm{=}6350\end{aligned}
$$

Ahmed alcançará Julia após 7 meses.

**Exercício**

No exercício, poderíamos ter movido os termos com a variável para o lado *direito* do sinal de igual e os termos numéricos para o lado *esquerdo*. Escolhemos não fazer isso, mas não há razão pela qual não poderíamos ter feito. Vamos explorar:

$$
\begin{aligned}5-2x&=5x-9 \\ 5-2x\addright{2x}&=5x-9\addright{2x} \\ 5&=7x-9 \\ 5\addright{9}&=7x-9\addright{9} \\ 14&=7x \\ \divideunder{14}{7}&=\divideunder{7x}{7} \\ 2&=x\end{aligned}
$$

A solução é a mesma de qualquer forma.

Além disso, poderíamos economizar uma etapa movendo os termos com a variável e os termos constantes em uma única etapa:

$$
\begin{aligned}5-2x&=5x-9 \\ 5-2x\addright{2x+9}&=5x-9\addright{2x+9} \\ 14&=7x \\ \divideunder{14}{7}&=\divideunder{7x}{7} \\ 2&=x\end{aligned}
$$

Para o bem de uma explicação lenta e cuidadosa, os exemplos deste capítulo moverão os termos com a variável e os termos numéricos em etapas separadas.

O próximo exemplo exige reduzir termos semelhantes.

**Exemplo**

Resolva para $n$ em $n-9+3n=n-3n$.

Começamos reduzindo os termos semelhantes. Depois disso, podemos separar os termos com $n$ e os termos constantes, procedendo como antes.

$$
\begin{aligned}n-9+3n&=n-3n \\ 4n-9&=-2n \\ 4n-9\subtractright{4n}&=-2n\subtractright{4n} \\ -9&=-6n \\ \divideunder{-9}{-6}&=\divideunder{-6n}{-6} \\ \frac{3}{2}&=n\end{aligned}
$$

Verificando a solução $\frac{3}{2}$:

$$
\begin{aligned}n-9+3n&=n-3n \\ \substitute{\frac{3}{2}}-9+3\left(\substitute{\frac{3}{2}}\right)&\wonder{=}\substitute{\frac{3}{2}}-3\left(\substitute{\frac{3}{2}}\right) \\ \frac{3}{2}-9+\frac{9}{2}&\wonder{=}\frac{3}{2}-\frac{9}{2} \\ \frac{12}{2}-9&\wonder{=}-\frac{6}{2} \\ 6-9&\confirm{=}-3\end{aligned}
$$

A solução da equação $n-9+3n=n-3n$ é $\frac{3}{2}$ e o conjunto solução é $\left\{\frac{3}{2}\right\}$.

**Exemplo**

Resolva para $a$ em $4 - (3 - a)=-2 - 2(2a + 1)$.

Desta vez, começamos simplificando cada lado da equação, o que envolve aplicar a propriedade distributiva e reduzir termos semelhantes. Aqui vai um lembrete para ter cuidado ao distribuir um sinal negativo sobre um grupo de termos.

$$
\begin{aligned}4-(3-a)&=-2-2(2a+1) \\ 4-3+a&=-2-4a-2 \\ 1+a&=-4-4a \\ 1+a\addright{4a}&=-4-4a\addright{4a} \\ 1+5a&=-4 \\ 1+5a\subtractright{1}&=-4\subtractright{1} \\ 5a&=-5 \\ \divideunder{5a}{5}&=\divideunder{-5}{5} \\ a&=-1\end{aligned}
$$

Verificando a solução $-1$:

$$
\begin{aligned}4-(3-a)&=-2-2(2a+1) \\ 4-(3-(\substitute{-1}))&\wonder{=}-2-2(2(\substitute{-1})+1) \\ 4-(4)&\wonder{=}-2-2(-1) \\ 0&\wonder{=}-2+2 \\ 0&\confirm{=}0\end{aligned}
$$

Portanto, a solução da equação é $-1$ e o conjunto solução é $\{-1\}$.

**Exercício**

## Revisitando Aplicações

Na seção, exploramos vários cenários de "problemas" que levavam a equações, mas não tentamos resolver essas equações. Vamos revisitar algumas dessas aplicações e tentar resolvê-las.

Aqui revisitamos o exemplo.

**Exemplo**

Uma banheira contém $2,5\,\text{m}^{3}$ de água. Mais água está sendo despejada a uma taxa de $1,75\,\text{m}^{3}$ por minuto. Quanto tempo levará até que a quantidade de água na banheira atinja $6,25\,\text{m}^{3}$?

Temos uma quantidade inicial de água ($2,5\,\text{m}^{3}$), uma taxa na qual a quantidade de água está mudando ($1,75\,\text{m}^{3}$) e uma quantidade final de água que vamos atingir ($6,25\,\text{m}^{3}$). Então podemos usar o padrão para modelagem de taxa de.

Devemos identificar claramente a variável primeiro, no entanto. A solução deve representar uma quantidade de tempo. Então uma variável razoável para usar é $t$. Seja $t$ a quantidade de tempo, em minutos, que leva para a banheira atingir $6,25\,\text{m}^{3}$. E temos a equação:

$$
 2,5 + 1,75t = 6,25 
$$

Agora temos as habilidades para resolver esta equação.

$$
\begin{aligned}2,5 + 1,75t &= 6,25 \\ 2,5 + 1,75t\subtractright{2,5} &= 6,25\subtractright{2,5} \\ 1,75t&= 3,75 \\ \divideunder{1,75t}{1,75}&=\divideunder{3,75}{1,75} \\ t&\approx2,14\end{aligned}
$$

Então levará cerca de 2,14 minutos para a banheira ter $6,25\,\text{m}^{3}$ de água.

Aqui revisitamos o exemplo.

**Exemplo**

O salário anual de Jakobi como enfermeiro este ano é $$\$73.290$$. Isso representa um aumento de $4\%$ sobre o salário do ano passado. Qual era o salário dele no ano anterior?

Assim que você entender que a solução será o salário de Jakobi do ano passado, é aí que você deve definir claramente uma variável. Como ela representará um salário, escolhemos usar $S$ como a variável. Seja $S$ o salário de Jakobi do ano passado.

Para montar a equação, precisamos pensar em como ele chegou ao salário deste ano. O empregador dele pegou o salário do ano passado e adicionou $4\%$ a ele. Em palavras, temos:

$$
 (\text{salário do ano passado})+(4\%\text{ do salário do ano passado}) = (\text{salário deste ano}) 
$$

Representamos "$4\%$ do salário do ano passado" com $0,04S$, já que 0,04 é o equivalente decimal de $4\%$. Então nossa equação é:

$$
 S + 0,04S = 73290 
$$

Agora temos as habilidades para resolver esta equação.

$$
\begin{aligned}S + 0,04S &= 73290 \\ 1,04S &= 73290 \\ \divideunder{1,04S}{1,04}&=\divideunder{73290}{1,04} \\ S&\approx70471\end{aligned}
$$

Então, no ano passado, o salário de Jakobi era cerca de $$\$70.471$$.

Aqui revisitamos o exercício.

**Exercício**

## Diferenciando entre Simplificar Expressões, Calcular o Valor de Expressões e Resolver Equações

Considere os três exemplos a seguir, que têm semelhanças na superfície, mas são fundamentalmente diferentes entre si.

**Exemplo**

Simplifique a expressão $10-3(x+2)$.

Aplique a propriedade distributiva com o $-3$ e depois reduza os termos semelhantes.

$$
\begin{aligned}10-3(x+2)&=10-3x-6 \\ &=-3x+4\end{aligned}
$$

Observe que nosso resultado final é uma *expressão*.

**Exemplo**

Calcule o valor da expressão $10-3(x+2)$ quando $x=2$.

Substitua 2 no lugar de $x$ na expressão:

$$
\begin{aligned}10-3(x+2)&=10-3(\substitute{2}+2) \\ &=10-3(4) \\ &=10-12 \\ &=-2\end{aligned}
$$

Observe que nosso resultado final aqui é um *número*.

**Exemplo**

Resolva a equação $10-3(x+2)=x-16$.

Siga o processo que temos usado nesta seção para resolver uma equação linear.

$$
\begin{aligned}10-3(x+2)&=x-16 \\ 10-3x-6&=x-16 \\ -3x+4&=x-16 \\ -3x+4\subtractright{x}&=x-16\subtractright{x} \\ -4x+4&=-16 \\ -4x+4\subtractright{4}&=-16\subtractright{4} \\ -4x&=-20 \\ \divideunder{-4x}{-4}&=\divideunder{-20}{-4} \\ x&=5\end{aligned}
$$

Então o conjunto solução é $\{5\}$.

Observe que nosso resultado final aqui é um *conjunto solução*.

*Simplificar*, *calcular o valor* e *resolver* são três tarefas algébricas diferentes. Os estudantes frequentemente usam esses termos de vocabulário incorretamente, usando um quando queriam dizer outro. Aqui está uma coleção resumida das diferenças que você deve entender entre essas tarefas algébricas.

**Exercício**

Associando Vocabulário

Associe cada peça de matemática com a tarefa que é mais provável de ser algo que você faria com ela.

##

**Exercício**

Descreva as cinco etapas que você pode precisar seguir ao resolver uma equação linear.

**Exercício**

Nesta seção há um lembrete para ter cuidado com números negativos ao fazer o quê?

**Exercício**

Explique o que há de errado em dizer "Preciso resolver $3x+x-8$."

##
