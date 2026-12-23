> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Notação científica

Números muito grandes e muito pequenos podem ser difíceis de escrever e de calcular. Esse tipo de número pode aparecer nas ciências. Por exemplo, em biologia, um fio de cabelo humano pode ter a espessura de 0,000181 metros. E a menor distância entre Marte e o Sol é de 206620000 metros. Acompanhar as casas decimais e os zeros extras aumenta a possibilidade de erros. Nesta seção, discutimos um formato usado para números muito grandes e muito pequenos chamado *notação científica*, que ajuda a amenizar os problemas com esses números.

## Noções básicas de notação científica

Uma manchete da CBS News de 3 de outubro de 2016 dizia:

> A dívida federal no ano fiscal de 2016 saltou para $$\$1.422.827.047.452{,}46$$ — isto é, $$\$12.036$$ por domicílio.

O artigo também afirma mais adiante:

> No encerramento do expediente em 30 de setembro de 2016, último dia do ano fiscal de 2016, ela havia subido para $$\$19.573.444.713.936{,}79$$.

Quando apresentados nesse formato, tentar compreender o valor desses números pode ser esmagador. Mais comumente, tais números seriam apresentados de forma descritiva:

- A dívida federal aumentou em 1,42 trilhão de dólares em 2016.
- A dívida federal era de 19,6 trilhões de dólares no encerramento do expediente em 30 de setembro de 2016.

Na ciência, no governo, nos negócios e em muitas outras áreas, não é incomum lidar com números muito grandes como esses. Quando os números ficam tão grandes, pode ser difícil distinguir quando um número tem onze dígitos e quando tem doze.

Temos uma linguagem descritiva para todos os números com base no valor posicional dos diferentes dígitos: unidades, dezenas, centenas, milhares, dezenas de milhares etc. Tendemos a nos apoiar mais nessa linguagem quando começamos a lidar com números maiores. Aqui está um quadro com alguns dos números mais comuns que vemos e usamos no mundo ao nosso redor:

*Potências de 10 com expoente inteiro positivo*

Cada número acima tem uma potência de dez correspondente, e essa potência de dez será importante à medida que começarmos a trabalhar com o conteúdo desta seção. Essa linguagem descritiva também abrange números ainda maiores: trilhão, quatrilhão, quintilhão, sextilhão, septilhão e assim por diante. Há também uma linguagem correspondente para descrever números muito pequenos, como milésimo, milionésimo, bilionésimo, trilionésimo etc.

Ao longo de séculos de progresso científico, a humanidade tornou-se cada vez mais consciente de números muito grandes e de medidas muito pequenas. Como um exemplo, a estrela mais próxima do nosso Sol é Próxima Centauri. Ela está a cerca de $40.000.000.000.000$ quilômetros do nosso Sol. Novamente, muitos acharão a linguagem descritiva mais fácil de ler: Próxima Centauri está a cerca de 40 trilhões de quilômetros do nosso Sol.

Para tornar os cálculos envolvendo tais números mais administráveis, foi estabelecida uma notação padronizada chamada "notação científica". A base da notação científica é o fato de que multiplicar ou dividir por uma potência de 10 desloca a vírgula decimal de um número tantas casas para a direita ou para a esquerda, respectivamente. Então, primeiro, vamos reservar um momento para revisar esse nível de aritmética básica.

**Exercício**

Multiplicar um número por $10^n$, em que $n$ é um número inteiro positivo, teve o efeito de deslocar a vírgula decimal $n$ casas para a direita.

Todo número pode ser escrito como o produto de um número entre 1 e 10 e uma potência de 10. Por exemplo, $650 = 6.5 \times 100$. Como $100 = 10^2$, também podemos escrever

$$
 650 = 6.5 \times 10^{2} 
$$

e este é o nosso primeiro exemplo de escrever um número em notação científica.

**Definição**

Um número positivo é escrito em *notação científica* quando tem a forma $a \times 10^n$, em que $n$ é um número inteiro e $1 \le a \lt 10 $. Em outras palavras, $a$ tem exatamente um dígito não nulo à esquerda da vírgula decimal. O expoente $n$ usado aqui é chamado de *ordem de grandeza* do número. O número $a$ às vezes é chamado de *significando* ou *mantissa*.

Algumas convenções não exigem que $a$ esteja entre 1 e 10, excluindo ambos os valores, mas essa é a convenção usada neste livro.

Algumas calculadoras e leituras de computador não conseguem exibir expoentes em sobrescrito. Em alguns casos, esses dispositivos exibirão a notação científica na forma `6.5E2` em vez de $6.5\times10^2$.

## Notação científica para números grandes

Para escrever um número maior que 10 em notação científica, como 89412, primeiro escreva o número com a vírgula decimal logo após seu primeiro dígito, como 8,9412. Agora conte quantas casas há entre onde a vírgula decimal estava originalmente e onde ela está agora.

$$
8.\overbrace{9412}^{4}
$$

Use essa contagem como a potência de 10. Neste exemplo, temos

$$
89412=8.9412\times10^4
$$

A notação científica comunica a "essência" do número (8,9412) e depois o seu tamanho, ou ordem de grandeza ($10^4$).

**Exemplo**

Para ter uma noção de como a notação científica funciona, vamos considerar comprimentos de tempo familiares convertidos em segundos.

Observe que aproximadamente 2,6 *milhões* de segundos é um mês, enquanto aproximadamente 2,5 *bilhões* de segundos é uma vida inteira.

**Exercício**

**Exercício**

## Notação científica para números pequenos

A notação científica também pode ser útil ao trabalhar com números menores que 1. Como vimos na Figura , podemos representar milhares, milhões, bilhões, trilhões etc. com expoentes inteiros positivos em 10. Podemos representar de forma semelhante números menores que 1 (que são escritos como décimos, centésimos, milésimos, milionésimos, bilionésimos, trilionésimos etc.) com expoentes inteiros *negativos* em 10. Essa relação é apresentada na Figura .

*Potências de 10 com expoente inteiro negativo*

Para ver como isso funciona com um dígito diferente de 1, vamos observar 0,005. Quando enunciamos 0,005 como um número, dizemos "5 milésimos". Assim, $0.005=5\times \frac{1}{1000}$. A fração $\frac{1}{1000}$ pode ser escrita como $\frac{1}{10^3}$, que sabemos ser equivalente a $10^{-3}$. Usando expoentes negativos, podemos então reescrever 0,005 como $5\times10^{-3}$. Esta é a notação científica de 0,005.

Na prática, geralmente não faremos tanta conta. Para escrever um número pequeno em notação científica, começamos como fizemos antes e colocamos a vírgula decimal atrás do primeiro dígito não nulo. Em seguida, contamos o número de casas decimais entre onde a vírgula estava originalmente e onde ela está agora. Lembre-se de que potências negativas de dez são usadas para ajudar a representar números muito pequenos (menores que 1) e potências positivas de dez são usadas para representar números muito grandes (maiores que 1). Então, para converter 0,005 em notação científica, temos:

$$
 0\overbrace{.\highlight{005}}^{3}=5\times 10^{-3} 
$$

**Exemplo**

Na mecânica quântica, há um valor importante chamado . Escrito como decimal, o valor da constante de Planck (arredondado para seis algarismos significativos) é

$$
 0.000\,000\,000\,000\,000\,000\,000\,000\,000\,000\,000\,662\,607 
$$

.

Em notação científica, esse número será $6.62607\times 10^{\mathord{?}}$. Para determinar o expoente, precisamos contar o número de casas desde onde a vírgula decimal está originalmente até onde vamos movê-la (seguindo o primeiro "6"):

$$
 0\overbrace{.\highlight{000\,000\,000\,000\,000\,000\,000\,000\,000\,000\,000\,6}}^{34\text{ casas}}62\,607 
$$

Assim, em notação científica, a Constante de Planck é $6.62607 \times 10^{-34}$. Será muito mais fácil usar $6.62607 \times 10^{-34}$ em um cálculo, e um benefício adicional é que a notação científica comunica rapidamente tanto o valor quanto a ordem de grandeza da Constante de Planck.

**Exercício**

**Exercício**

**Exercício**

## Multiplicação e divisão usando notação científica

Uma das principais razões para ter notação científica é tornar mais fáceis os cálculos envolvendo números imensamente grandes ou pequenos. Ao separar a ordem de grandeza na notação científica, podemos separar qualquer cálculo em dois componentes.

**Exemplo**

Em 30 de setembro de 2016, a dívida federal dos EUA era de cerca de $$\$19.600.000.000.000$$ e a população dos EUA era de cerca de $323.000.000$. Qual era a dívida média por pessoa naquele dia?

1. Calcule a resposta usando os números fornecidos, que não estão em notação científica.
2. Primeiro, confirme que os valores dados em notação científica são $1.96 \times 10^{13}$ e $3.23 \times 10^8$. Em seguida, calcule a resposta usando notação científica.

Foi pedido que respondêssemos à mesma pergunta, mas realizando o cálculo com duas abordagens diferentes. Em ambos os casos, precisaremos dividir a dívida pela população.

1. Podemos precisar usar uma calculadora para lidar com números tão grandes, e temos que ter cuidado para digitar a quantidade correta de `0`s.
   $$
   \frac{19600000000000}{323000000}\approx 60681.11
   $$
2. Para realizar esse cálculo usando notação científica, nosso trabalho começaria montando o quociente como $\frac{1.96 \times 10^{13}}{3.23 \times 10^8}$. Dividir esse quociente segue o mesmo processo que fizemos com expressões variáveis do mesmo formato, como $\frac{1.96 w^{13}}{3.23 w^8}$. Em ambas as situações, dividiremos os coeficientes e depois usaremos as propriedades dos expoentes para simplificar as potências.
   $$
   \begin{aligned}\frac{1.96 \times 10^{13}}{3.23 \times 10^8} &= \frac{1.96 }{3.23} \times\frac{10^{13}}{ 10^8} \\ &\approx 0.6068111 \times 10^5 \\ &\approx 60681.11\end{aligned}
   $$

A dívida federal per capita nos EUA em 30 de setembro de 2016 era de cerca de $$\$60.681{,}11$$ por pessoa. Ambos os cálculos nos dão a mesma resposta, mas o cálculo que usa notação científica tem menos margem para erro e nos permite realizar o cálculo como duas etapas menores.

Sempre que multiplicamos ou dividimos números escritos em notação científica, devemos separar o cálculo dos coeficientes do cálculo das potências de dez, assim como simplificamos expressões anteriores usando variáveis e as propriedades dos expoentes.

**Exemplo**

1. Multiplique $\left( 2\times 10^5 \right)\left( 3\times10^4 \right)$.
2. Divida $\dfrac{8\times 10^{17}}{4\times 10^2}$.

Simplificaremos as partes do significando/mantissa como uma etapa e depois simplificaremos as potências de 10 como uma etapa separada.

1. $$
\begin{aligned}[t] \left( 2\times 10^5 \right)\left( 3\times10^4 \right) &= \left( 2\times 3 \right)\times \left(10^5 \times 10^4 \right)\\ &= 6 \times 10^{9} \end{aligned}
$$
2. $$
\begin{aligned}[t] \frac{8 \times 10^{17}}{4\times 10^2} &= \frac{8}{4} \times \frac{10^{17}}{10^2}\\ &= 2 \times 10^{15} \end{aligned}
$$

Frequentemente, quando multiplicamos ou dividimos números em notação científica, o valor resultante não estará em notação científica. Suponha que estivéssemos multiplicando $\left( 9.3\times 10^{17} \right)\left( 8.2 \times 10^{-6} \right)$ e precisássemos declarar nossa resposta usando notação científica. Começaríamos como fizemos anteriormente:

$$
\begin{aligned}\left( 9.3\times 10^{17} \right)\left( 8.2 \times 10^{-6} \right) &=\left( 9.3\times 8.2 \right)\times \left( 10^{17} \times 10^{-6} \right) \\ &= 76.26 \times 10^{11}\end{aligned}
$$

Embora este seja um valor correto, ele não está escrito usando notação científica. Uma maneira de converter essa resposta em notação científica é transformar apenas o coeficiente em notação científica e ignorar momentaneamente a potência de dez:

$$
\begin{aligned}&=\highlight{76.26} \times 10^{11} \\ &= \highlight{7.626 \times 10^1} \times 10^{11}\end{aligned}
$$

Agora que o coeficiente se encaixa no formato adequado, podemos combinar as potências de dez e ter nossa resposta escrita usando notação científica.

$$
\begin{aligned}&=7.626 \times \highlight{10^1 \times 10^{11}} \\ &= 7.626 \times 10^{12}\end{aligned}
$$

**Exemplo**

Multiplique ou divida conforme indicado. Escreva sua resposta usando notação científica.

1.
2.

Novamente, separaremos o trabalho do significando/mantissa do trabalho das potências de dez. Se o coeficiente resultante não estiver entre 1 e 10, precisaremos ajustar esse coeficiente para colocá-lo em notação científica.

1. $$
\begin{aligned}[t] \left( 8 \times 10^{21} \right)\left( 2 \times 10^{-7} \right) &= \left( 8 \times 2 \right)\times\left( 10^{21} \times 10^{-7} \right)\\ &= \highlight{16} \times 10^{14}\\ &= \highlight{1.6\times 10^1} \times 10^{14}\\ &= 1.6 \times 10^{15} \end{aligned}
$$

   Precisamos lembrar de aplicar a  propriedade do produto  para expoentes às potências de dez.
2. $$
\begin{aligned}[t] \frac{ 2 \times 10^{-6} }{ 8 \times 10^{-19} } &= \frac{ 2 }{ 8 }\times\frac{ 10^{-6} }{ 10^{-19} }\\ &= \highlight{0.25} \times 10^{13}\\ &= \highlight{2.5\times 10^{-1}} \times 10^{13}\\ &= 2.5 \times 10^{12} \end{aligned}
$$

Há momentos em que teremos que elevar números escritos em notação científica a uma potência. Por exemplo, suponha que tenhamos que encontrar a área de um quadrado cujo lado é $3\times 10^7$ metros. Para realizar esse cálculo, primeiro lembramos a fórmula da área de um quadrado, $A=s^2$, e depois substituímos $3\times 10^7$ por $s$: $A = \left( 3\times 10^7 \right)^2$. Para realizar esse cálculo, precisaremos lembrar de usar a  propriedade do produto elevado a uma potência  e a  propriedade da potência elevada a uma potência :

$$
\begin{aligned}A &= \left( 3\times 10^7 \right)^2 \\ &= \left( 3\right)^2 \times \left(10^7 \right)^2 \\ &= 9 \times 10^{14}\end{aligned}
$$

##

**Exercício**

Qual número é muito grande e qual número é muito pequeno?

$$
 9.99\times10^{-47}\qquad1.01\times10^{23} 
$$

**Exercício**

Como algumas telas de computador/calculadora não conseguem exibir um expoente, como um computador/calculadora poderia exibir o número $2.318\times10^{13}$?

**Exercício**

Por que nos damos ao trabalho de ter notação científica para números?

##
