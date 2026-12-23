> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Modelagem com Equações e Inequações

Uma das razões pelas quais a matemática é importante é que ela permite modelar situações da vida real e, em seguida, usar esse modelo para fazer e responder perguntas sobre o mundo real. Nesta seção, praticamos a montagem de uma equação (ou inequação) a partir de um cenário contextualizado, e isso é uma forma de modelagem.

## Traduzindo Frases em Expressões Algébricas e Equações/Inequações

Existem certas frases curtas e expressões em inglês que têm significado matemático e podem aparecer em um cenário de modelagem. A tabela a seguir traduz algumas dessas frases em expressões algébricas.

As vírgulas importam em inglês, e aqui está um exemplo. Uma expressão como "duas vezes um número aumentado de três" significa $2(x+3)$. A multiplicação está acontecendo entre "dois" e "um número aumentado de três". Isso é diferente de "duas vezes um número, aumentado de três", que significa $2x+3$. A vírgula indica uma pausa onde a multiplicação pode ser concluída, e então a adição pode acontecer.

Frases completas podem estar comunicando uma equação ou inequação. Sugerimos dividir as frases em partes menores. Geralmente há uma palavra ou frase que corresponde ao sinal de igual ou a um dos símbolos de inequação. Por exemplo, "é" pode corresponder a um sinal de igual. Essas palavras/frases estão destacadas nesta tabela.

Praticar a tradução dessas frases e sentenças do inglês para expressões, equações e inequações matemáticas será útil para problemas que têm contexto. Nos exercícios desta seção, você encontrará tais exercícios de prática.

## Modelos de Taxa

Uma *taxa* é uma medida que nos diz quanto uma quantidade está mudando em relação a como alguma outra quantidade está mudando. Por exemplo, o número de pessoas na Terra está crescendo cerca de 2,6 pessoas por segundo. O tempo passa segundo a segundo e, à medida que essa mudança no tempo acontece, temos um ganho líquido de cerca de 2,6 pessoas. A taxa que estamos discutindo é $2{,}6\,\frac{\text{pessoas}}{\text{s}}$. Observe que a unidade dessa taxa é fracionária — isso é comum com taxas.

Uma classe comum de aplicações de modelagem envolve taxas como essas. Vamos examinar um primeiro exemplo.

**Exemplo**

Sua conta poupança começa com $$\$500$$. Então, a cada mês, há um depósito automático de $$\$150$$. Você precisa de $$\$1700$$ para pagar o depósito de um novo apartamento. Escreva uma equação cuja solução represente quanto tempo isso levará.

Você entende cada um dos números nesse contexto e o que eles realmente significam? O 500 é um número que importa apenas *uma vez* na história dessa conta bancária: é quanto dinheiro havia quando começamos a fazer depósitos automáticos. O 1700 também importa apenas *uma vez*: no final, teremos essa quantia de dinheiro.

Mas o 150 é diferente. Mês após mês, o saldo da conta aumenta em $$\$150$$. Esse número é usado repetidamente no cenário. Pode parecer apenas um valor em dólares, mas na verdade é uma *taxa*: é $150\,\frac{\text{dólar}}{\text{mês}}$.

Se você tiver alguma incerteza sobre como entender um valor de taxa, pode ajudar montar uma tabela. Sabemos que o saldo da conta está mudando mês a mês, então faz sentido acompanhar os meses e o saldo da conta.

Na primeira coluna, avançamos um mês de uma linha para a próxima. Na segunda coluna, avançamos $$\$150$$ de uma linha para a próxima. Se você consegue montar uma tabela como essa, então está lidando com uma taxa. Na segunda coluna, os valores aumentam em 150 dólares. Na primeira coluna, os valores aumentam em 1 mês. A taxa com que estamos trabalhando vem da divisão desses valores: $\frac{150\,\text{dólares}}{1\,\text{mês}}$, que é simplesmente $150\,\frac{\text{dólar}}{\text{mês}}$.

Agora que dedicamos um tempo para garantir que entendemos o significado dos números nessa história, podemos tentar fazer o que nos foi pedido: escrever uma equação cuja solução represente quanto tempo levará para atingir $$\$1700$$. É bastante importante *identificar claramente qual variável* usaremos. Nossa tarefa é escrever uma equação cuja solução represente "quanto tempo", e estamos medindo o tempo em meses. Então, uma escolha perfeitamente adequada é deixar $m$ ser nossa variável, onde $m$ representa o número de meses que levará para atingir $$\$1700$$. (Outra escolha comum seria usar $t$, já que representa uma quantidade de tempo.)

Como será a equação? Para este exemplo, vamos voltar à tabela que fizemos antes. Havia um padrão conectando a coluna da esquerda à coluna da direita? Por exemplo, na coluna da esquerda há uma linha em que 3 meses se passaram. Nesse momento, temos $$\$950$$. Como esse $$\$950$$ surgiu? Bem, começamos com $$\$500$$ e então adicionamos $$\$150$$ não uma vez, não duas vezes, mas três vezes. Como equação:

$$
 500+150(3)=950 
$$

Pensando dessa forma, podemos ampliar a tabela para mostrar esse padrão e estendê-lo para quando $m$ meses se passaram, mesmo sem ter um valor em mente para $m$.

*Valor na Conta Poupança*

Queremos que haja $$\$1700$$ no final, então aparentemente queremos:

$$
 500 + 150m = 1700 
$$

E esse era o nosso objetivo: escrever essa equação. No momento, não estamos interessados em resolver essa equação de fato. A habilidade de *montar* essa equação já é desafiadora o suficiente, e esta seção se concentra apenas nessa montagem.

Há algumas coisas que vale a pena observar neste último exemplo. Havia um *valor inicial* para o saldo da conta ($$\$500$$), uma *taxa* pela qual o saldo da conta estava mudando ($150\,\frac{\text{dólares}}{\text{mês}}$) e um *valor final* (*\$1700*). No final, tínhamos a equação

$$
 (\text{valor inicial}) \pm (\text{taxa})\cdot\text{variável} = (\text{valor final}) 
$$

e a variável representava quanto a outra quantidade (o tempo, neste caso, não o saldo da conta) mudou. O $\pm$ é um $+$ se a quantidade está crescendo, e é um $-$ se a quantidade está diminuindo. Essa é uma configuração comum para modelagem com taxas.

**Exemplo**

Uma banheira contém $2{,}5\,\text{m}^{3}$ de água. Mais água está sendo despejada a uma taxa de $1{,}75\,\text{m}^{3}$ por minuto. Escreva uma equação cuja solução represente quando a quantidade de água na banheira atingirá $6{,}25\,\text{m}^{3}$.

Neste exemplo, temos uma quantidade inicial de água ($2{,}5\,\text{m}^{3}$), uma taxa pela qual a quantidade de água está mudando ($1{,}75\,\text{m}^{3}$) e uma quantidade final de água que vamos atingir ($6{,}25\,\text{m}^{3}$). Então podemos usar o padrão para modelagem com taxas de   .

Devemos identificar claramente a variável primeiro, no entanto. A solução deve representar uma quantidade de tempo. Então, uma variável razoável de usar é $t$. Seja $t$ a quantidade de tempo, em minutos, que leva para a banheira atingir $6{,}25\,\text{m}^{3}$. E temos a equação:

$$
 2{,}5 + 1{,}75t = 6{,}25 
$$

(Não estamos preocupados em resolver essa equação neste momento.)

**Exercício**

**Exercício**

## Aplicações com Porcentagem

a seção  revisa os fundamentos de trabalhar com porcentagens. Aqui examinamos alguns cenários em que há uma equação a ser montada com base em porcentagens. Uma consideração importante é que, ao fazer matemática com porcentagens, quase sempre é melhor reescrever cada porcentagem como um decimal. Por exemplo, $18\%$ deve ser escrito como 0,18 se você for usá-lo para fazer álgebra ou aritmética.

**Exemplo**

O salário anual de Jakobi como enfermeiro este ano é $$\$73.290$$. Isso ocorre após um aumento de $4\%$ sobre o salário do ano passado. Escreva uma equação linear modelando esse cenário, em que a solução represente o salário de Jakobi do ano anterior.

Assim que você entender que a solução será o salário de Jakobi do ano passado, é o momento de definir claramente uma variável. Como ela representará um salário, escolhemos usar $S$ como a variável. Seja $S$ o salário de Jakobi do ano passado.

Para montar a equação, precisamos pensar em como ele chegou ao salário deste ano. O empregador dele pegou o salário do ano passado e adicionou $4\%$ a ele. Em um diagrama, temos:

$$
 (\text{salário do ano passado})+(4\%\text{ do salário do ano passado}) = (\text{salário deste ano}) 
$$

Representamos "$4\%$ do salário do ano passado" com $0{,}04S$, já que 0,04 é o equivalente decimal de $4\%$. Então nossa equação é:

$$
 S + 0{,}04S = 73290 
$$

Por enquanto não estamos tentando resolver essa equação, apenas praticando como montá-la.

Podemos ver um padrão aqui que pode ajudar com futuras aplicações de porcentagem.

$$
 (\text{valor inicial}) \pm (\text{porcentagem como decimal})\cdot(\text{valor inicial}) = (\text{valor final}) 
$$

Na situação de Jakobi, o salário dele aumentou, então os símbolos $\pm$ seriam um $+$. Podemos imaginar outras aplicações (como um desconto em uma loja de roupas) em que o valor inicial é reduzido, e então o símbolo $\pm$ seria um $-$.

Observe que a variável na situação de Jakobi é um valor inicial e aparece duas vezes na equação. Isso é comum na modelagem de aplicações com porcentagem.

**Exercício**

**Exemplo**

O custo de uma geladeira após um desconto de $15\%$ é $$\$612$$. Escreva uma equação linear modelando esse cenário em que o preço original da geladeira (antes de o desconto ser aplicado) é a solução.

Vamos deixar $p$ ser o preço original da geladeira. Para obter o preço com desconto, teríamos que pegar o preço original e *subtrair* $15\%$ desse valor. Em um diagrama, temos:

$$
 (\text{preço original})-(15\%\text{ do preço original}) = (\text{preço com desconto}) 
$$

Então, dados os detalhes dessa promoção da geladeira e nossa escolha de usar $p$ para representar o preço original, temos:

$$
 p - 0{,}15p = 612 
$$

Ficamos satisfeitos em escrever essa equação e não precisamos resolvê-la por enquanto.

**Exercício**

## Inequações na Modelagem

Ocasionalmente, uma equação não é a ferramenta mais adequada para um modelo, e uma inequação é melhor. Para identificar quando uma inequação é mais apropriada, procure palavras/frases como "pelo menos", "no máximo", "mínimo", "máximo", "não mais que", "não menos que" e outras.

**Exemplo**

A empresa de compartilhamento de carros Zipcar tem uma taxa de cadastro única de $$\$35$$ e cobra $$\$9{,}50$$ por hora pelo uso de seus veículos. Hana quer usar a Zipcar neste semestre e tem um orçamento máximo de $$\$300$$. Escreva uma inequação linear representando esse cenário, em que o conjunto solução represente quantas horas no total, neste semestre, ela poderia usar um veículo Zipcar.

A solução representará um número de horas, que é uma quantidade de tempo. Então escolhemos usar $t$ como a variável. Seja $t$ o número de horas que Hana dirige um Zipcar neste semestre.

Este exercício é muito parecido com os exercícios de taxa da subseção . Temos uma despesa inicial: a taxa de cadastro única de $$\$35$$. Temos uma taxa: $9{,}50\,\frac{\text{dólar}}{\text{hora}}$. E temos um custo final com que trabalhar: $$\$300$$. No entanto, não estamos exatamente tentando fazer Hana gastar todo o seu orçamento, então não é apropriado escrever a equação $35 + 9{,}50t = 300$. Os $$\$300$$ são o *máximo* dela. É totalmente aceitável (e incentivado!) que ela gaste menos que isso. Então precisamos montar isso usando um símbolo de inequação. Precisamos de

$$
\begin{aligned}(\text{taxa de cadastro}) + (\text{custo das horas dirigidas}) &\leq (\text{máximo do orçamento}) \\ 35 + 9{,}50t &\leq 300\end{aligned}
$$

Por enquanto, basta escrever essa inequação, e vamos resolvê-la mais tarde.

**Exercício**

##

**Exercício**

Em um problema em que há algum tipo de taxa, pode ajudar você a entender o padrão se você fizer um .

**Exercício**

É comum encontrar um problema em que alguma porcentagem é adicionada ou subtraída de um valor original desconhecido. Com a abordagem descrita nesta seção para montar uma equação, quantas vezes você usará a variável em uma equação como essa?

**Exercício**

Há alguma diferença entre estas três frases, ou todas significam a mesma coisa?

-
-
-

##
