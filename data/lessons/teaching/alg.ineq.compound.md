> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Inequações Compostas

Na versão mais recente do SAT (um exame que frequentemente qualifica estudantes para faculdades), a pontuação mínima que você pode obter é 400 e a pontuação máxima que você pode obter é 1600. Isso significa que apenas números entre 400 e 1600, incluindo esses extremos, são pontuações possíveis. Representar todos esses valores em uma reta numérica seria algo como:

*Pontuações possíveis no SAT*

Voltando à afirmação original, "a pontuação mínima que você pode obter é 400 e a pontuação máxima que você pode obter é 1600", isso na verdade diz duas coisas. Primeiro, diz que $(\text{uma pontuação no SAT})\geq400$ e, segundo, que $(\text{uma pontuação no SAT})\le1600$. Quando combinamos duas inequações como essas em um único problema, isso se torna uma *inequação composta*.

Nossas vidas são frequentemente limitadas pelas inequações compostas da realidade: você precisa comprar materiais suficientes para completar seu projeto, mas só cabe tanta coisa no seu veículo; você gostaria de terminar sua faculdade mais cedo, mas tem apenas uma certa quantia de dinheiro e tempo para dedicar aos seus cursos; você gostaria de uma horta grande o suficiente para lhe fornecer legumes durante todo o verão, mas seu quintal ou varanda só recebe uma certa quantidade de sol. No restante desta seção, esperamos esclarecer como pensar matematicamente sobre problemas como esses.

Antes de continuar, uma revisão sobre como funciona a notação de intervalos pode ser útil, e você pode se beneficiar ao revisitar a Seção . Depois, uma revisão sobre como resolver inequações lineares também pode lhe beneficiar, que você pode revisitar na Seção  e na Seção .

## Uniões de Intervalos

**Definição**

A *união* de dois conjuntos, $A$ e $B$, é o conjunto de todos os elementos contidos em $A$ ou em $B$ (ou em ambos). Escrevemos $A\cup B$ para indicar a união dos dois conjuntos.

Em outras palavras, a união de dois conjuntos é o que você obtém se jogar todos os números de ambos os conjuntos em um conjunto maior.

**Exemplo**

A união dos conjuntos $\{1,2,3,4\}$ e $\{3,4,5,6\}$ é o conjunto de todos os elementos de qualquer um dos conjuntos. Então $\{\highlight{1,2,3,4}\}\cup\{3,4,\highlight{5,6}\}=\{\highlight{1,2,3,4,5,6}\}$. Observe que não escrevemos duplicatas.

**Exemplo**

Visualize a união dos conjuntos $(-\infty,4)$ e $[7,\infty)$.

Primeiro, fazemos uma reta numérica com ambos os intervalos desenhados para entender o que ambos os conjuntos significam.
Os dois intervalos devem ser vistos como um único objeto ao declarar a união, então aqui está a representação da união. Parece a mesma, mas agora é o gráfico de um único conjunto.

*Um esboço em reta numérica de $(-\infty,4)\cup[7,\infty)$*

**Definição**

A *interseção* de dois conjuntos, $A$ e $B$, é o conjunto de todos os elementos que estão em $A$*e*$B$. Escrevemos $A\cap B$ para indicar a interseção dos dois conjuntos.

Em outras palavras, a interseção de dois conjuntos é onde os dois conjuntos se sobrepõem.

**Exemplo**

A interseção dos conjuntos $\{1,2,3,4\}$ e $\{3,4,5,6\}$ é o conjunto de todos os elementos que são comuns a ambos os conjuntos. Então $\{1,2,\highlight{3,4}\}\cap\{\highlight{3,4},5,6\}=\{\highlight{3,4}\}$.

**Exemplo**

Encontre a interseção dos conjuntos $(-\infty,5)$ e $[3,\infty)$.

Para encontrar a interseção dos conjuntos $(-\infty,5)$ e $[3,\infty)$, primeiro desenhamos uma reta numérica com ambos os intervalos para visualizar onde os conjuntos se sobrepõem.
Lembre-se de que a interseção de dois conjuntos é o conjunto dos números comuns a ambos os conjuntos. Em português, poderíamos dizer que as linhas se sobrepõem em todos os números entre $-3$ e 5. Essa descrição é a mesma que o intervalo $[-3,5)$.
Em conclusão,

$$
[-3,\infty)\cap(-\infty,5)=[-3,5)
$$

.

**Observação**

Observe que toda interseção de dois intervalos pode e deve ser simplificada de alguma forma. Por outro lado, *existem* uniões que não podem ser simplificadas algebricamente. Por exemplo, se os dois conjuntos não têm nada em comum, como em $(-\infty,4)$ e $[7,\infty)$ novamente, então a união é simplesmente $(-\infty,4)\cup[7,\infty)$, que é a nossa simplificação final.

**Exemplo**

Simplifique as interseções e uniões.

1. $(-\infty,12)\cup[-3,\infty)$
2. $(-\infty,12)\cap[-3,\infty)$
3. $(-\infty,-2]\cup[4,\infty)$
4. $(-\infty,-2]\cap[4,\infty)$

1) $(-\infty,12)\cup[-3,\infty)=\mathbb{R}$
2) $(-\infty,12)\cap[-3,\infty)=[-3,12)$
3) $(-\infty,-2]\cup[4,\infty)=(-\infty,-2]\cup[4,\infty)$

   Essa união não pode ser simplificada porque os dois conjuntos não têm nada em comum.
4) $(-\infty,-2]\cap[4,\infty)=\emptyset$

   Como os dois conjuntos não têm nada em comum, sua interseção é vazia.

**Observação**

Nesta seção, usamos principalmente a notação de intervalos para responder às perguntas. Lembre-se de que também podemos usar a notação de construção de conjuntos. Por exemplo, o conjunto $[3,\infty)$ também pode ser escrito como $\{x\mid x\ge 3\}$.

## Inequações Compostas com "Ou"

**Definição**

Uma *inequação composta* é um agrupamento de duas ou mais inequações em uma declaração de inequação maior. Elas geralmente vêm em dois tipos: inequações com "ou" e com "e". Para um exemplo de inequação composta com "ou", você pode ganhar um desconto no cinema se sua idade for menor que 13*ou* maior que 64. Para um exemplo de inequação composta com "e", para comprar uma bebida em um bar no Oregon, você precisa ter mais de 21 anos *e* ter dinheiro para a bebida. Você precisa cumprir *ambos* os requisitos.

Em matemática, o termo técnico *ou* significa "um ou ambos". Então, matematicamente, se perguntássemos se você gostaria de "bolo de chocolate *ou* torta de maçã" de sobremesa, suas escolhas seriam "bolo de chocolate", "torta de maçã" ou "ambos bolo de chocolate e torta de maçã". Isso é ligeiramente diferente do "ou" em português, que geralmente significa "um ou o outro, mas não ambos".

"Ou" aparece em matemática entre equações (como ao resolver uma equação do 2º grau, você pode acabar com "$x=2$ ou $x=-3$") ou entre inequações (que é o que vamos discutir agora).

**Observação**

A definição de "ou" é muito próxima da definição de uma união, em que você combina elementos de um ou de ambos os conjuntos. De fato, quando você tem um "ou" entre inequações em uma inequação composta, para encontrar o conjunto solução da inequação composta, você encontra a união dos conjuntos solução de cada uma das partes.

**Exemplo**

Resolva a inequação composta.

$$
 x\le 1\quad\text{ou}\quad x\gt 4 
$$

Escrever o conjunto solução dessa inequação composta não requer nenhuma álgebra prévia, porque cada uma das inequações já está resolvida para $x$. A primeira coisa que devemos fazer é entender o que cada inequação está dizendo usando um gráfico.
Uma declaração com "ou" se torna uma união de conjuntos solução, então o conjunto solução da inequação composta deve ser:

$$
 (-\infty,1]\cup(4,\infty) 
$$

.

**Exemplo**

Resolva a inequação composta.

$$
 3-5x\gt-7\quad\text{ou}\quad2-x\le-3 
$$

Primeiro, precisamos fazer alguma álgebra para isolar $x$ em cada parte. Observe que vamos fazer álgebra nas duas partes simultaneamente. Observe também que o símbolo matemático "ou" deve ser escrito em cada linha.

$$
\begin{aligned}3-5x&\gt-7&\text{ou}&& 2-x&\le-3 \\ -5x&\gt-10&\text{ou}&& -x&\le-5 \\ \divideunder{-5x}{-5}&\mathbin{\highlight{\lt}}\divideunder{-10}{-5}&\text{ou}&& \divideunder{-x}{-1}&\mathbin{\highlight{\geq}}\divideunder{-5}{-1} \\ x&\lt2&\text{ou}&& x&\geq5\end{aligned}
$$

O conjunto solução da inequação composta $x\lt2$ é $(-\infty,2)$ e o conjunto solução de $x\ge5$ é $[5,\infty)$. Para fazer a parte do "ou" do problema, precisamos tomar a união desses dois conjuntos. Vamos primeiro fazer um gráfico dos conjuntos solução para visualizar o problema.
A união combina ambos os conjuntos solução em um só, e então

$$
 (-\infty,2)\cup[5,\infty) 
$$

Terminamos o problema, mas, para fins de completude, vamos tentar verificar se nossa resposta é razoável.

- Primeiro, vamos escolher um número que *não* está no nosso conjunto solução proposto. Vamos escolher arbitrariamente $\highlight{3}$.
  $$
  \begin{aligned}3-5x&\gt-7&\text{ou}&& 2-x&\le-3 \\ 3-5(\highlight{3})&\wonder{\gt}-7&\text{ou}&& 2-(\highlight{3})&\wonder{\le}-3 \\ -9&\reject{\gt}-7&\text{ou}&& -1&\reject{\le}-3\end{aligned}
  $$
  Esse valor tornou *ambas* as inequações falsas, e é por isso que 3 não está no nosso conjunto solução.
- Em seguida, vamos escolher um número que *está* na nossa região solução. Vamos escolher arbitrariamente $\highlight{1}$.
  $$
  \begin{aligned}3-5x&\gt-7&\text{ou}&& 2-x&\le-3 \\ 3-5(\highlight{1})&\wonder{\gt}-7&\text{ou}&& 2-(\highlight{1})&\wonder{\le}-3 \\ -12&\confirm{\lt}-7&\text{ou}&& -1&\reject{\leq}-3\end{aligned}
  $$
  Esse valor tornou *uma* das inequações verdadeira. Como esta é uma declaração com "ou", apenas uma *ou* a outra parte precisa ser verdadeira para tornar a inequação composta verdadeira.
- Por último, o que acontecerá se escolhermos um valor que estava na outra região solução na  Figura , como o número $\highlight{6}$?
  $$
  \begin{aligned}3-5x&\gt-7&\text{ou}&& 2-x&\le-3 \\ 3-5(\highlight{6})&\wonder{\gt}-7&\text{ou}&& 2-(\highlight{6})&\wonder{\le}-3 \\ -27&\reject{\gt}-7&\text{ou}&& -4&\confirm{\le}-3\end{aligned}
  $$
  Essa solução tornou a *outra* parte da inequação verdadeira.

Isso completa a verificação. Números dentro da região solução tornam a inequação composta verdadeira e números fora da região solução tornam a inequação composta falsa.

**Exemplo**

Resolva a inequação composta.

$$
 \frac{3}{4}t+2\le \frac{5}{2}\quad\text{ou}\quad -\frac{1}{2}(t-3)\lt -2 
$$

Primeiro, vamos resolver cada inequação para $t$. Lembre-se de que geralmente tentamos eliminar os denominadores multiplicando ambos os lados pelo menor denominador comum.

$$
\begin{aligned}\frac{3}{4}t+2&\le \frac{5}{2}&\text{ou}&& -\frac{1}{2}(t-3)&\lt -2 \\ \multiplyleft{4}\left(\frac{3}{4}t+2\right)&\le \multiplyleft{4}\frac{5}{2}&\text{ou}&& \multiplyleft{2}\left(-\frac{1}{2}(t-3)\right)&\lt \multiplyleft{2}(-2) \\ 3t+8&\le 10&\text{ou}&& -t+3&\lt -4 \\ 3t&\le 2&\text{ou}&& -t&\lt -7 \\ \divideunder{3t}{3}&\le \divideunder{2}{3}&\text{ou}&& \divideunder{-t}{-1}&\mathbin{\highlight{\gt}} \divideunder{-7}{-1} \\ t&\le\frac{2}{3}&\text{ou}&& t&\gt 7\end{aligned}
$$

O conjunto solução de $t\le \frac{2}{3}$ é $\left(-\infty,\frac{2}{3}\right]$ e o conjunto solução de $t\gt 7$ é $(7,\infty)$. A  Figura  mostra esses dois conjuntos.
Observe que os dois conjuntos não se sobrepõem, então não haverá como simplificar a união. Assim, o conjunto solução da inequação composta é:

$$
 \left(-\infty,\frac{2}{3}\right]\cup(7,\infty) 
$$

**Exemplo**

Resolva a inequação composta.

$$
 3y-15\gt 6\quad\text{ou}\quad7-4y\ge y-3 
$$

Primeiro, resolvemos cada inequação para $y$.

$$
\begin{aligned}3y-15&\gt 6&\text{ou}&& 7-4y&\ge y-3 \\ 3y&\gt 21&\text{ou}&& -5y&\ge -10 \\ \divideunder{3y}{3}&\gt \divideunder{21}{3}&\text{ou}&& \divideunder{-5y}{-5}&\mathbin{\highlight{\le}} \divideunder{-10}{-5} \\ y&\gt 7&\text{ou}&& y&\le 2\end{aligned}
$$

O conjunto solução de $y\gt 7$ é $(7,\infty)$ e o conjunto solução de $y\le 2$ é $(-\infty,2]$. A  Figura  mostra esses dois conjuntos.
Então o conjunto solução da inequação composta é:

$$
 (-\infty,2]\cup(7,\infty) 
$$

## Inequações de Três Partes

Existem dois tipos diferentes de inequações compostas com "e". Um tipo tem uma expressão que está "entre" dois valores, como $A \lt B \le C$, que chamaremos de "inequações de três partes". O outro tipo tem duas inequações unidas pela palavra "e", como em $A \lt B \text{ e } C\geq D$. Vamos começar com as inequações de três partes.

A inequação $1\leq 2\lt 3$ diz muito mais do que você imagina. Ela na verdade diz quatro inequações simples diferentes, que estão destacadas para você ver.

$$
 \highlight{1}\mathbin{\highlight{\leq}}\highlight{2}\mathbin{\lowlight{\lt}}\lowlight{3}\quad \highlight{1}\mathbin{\highlight{\leq}}\lowlight{2}\mathbin{\lowlight{\lt}}\highlight{3}\quad \highlight{1}\mathbin{\lowlight{\leq}}\lowlight{2}\mathbin{\highlight{\lt}}\highlight{3}\quad \lowlight{1}\mathbin{\lowlight{\leq}}\highlight{2}\mathbin{\highlight{\lt}}\highlight{3} 
$$

Isso pode parecer trivial à primeira vista, mas se você se deparar com uma inequação como $-1\lt3\geq2$, à primeira vista pode parecer razoável; no entanto, na realidade, você precisa verificar se *todas as quatro* inequações lineares fazem sentido. Elas estão destacadas aqui.

$$
 \highlight{-1}\mathbin{\highlight{\lt}}\highlight{3}\mathbin{\lowlight{\geq}}\lowlight{2}\quad \highlight{-1}\mathbin{\highlight{\lt}}\lowlight{3}\mathbin{\lowlight{\geq}}\highlight{2}\quad \highlight{-1}\mathbin{\lowlight{\lt}}\lowlight{3}\mathbin{\highlight{\geq}}\highlight{2}\quad \lowlight{-1}\mathbin{\lowlight{\lt}}\highlight{3}\mathbin{\highlight{\geq}}\highlight{2} 
$$

Uma dessas inequações é falsa: $-1\ngeq2$. Isso implica que toda a inequação original, $-1\lt3\geq2$, é um absurdo.

**Exemplo**

Decida se as seguintes inequações são verdadeiras ou falsas.

1. Verdadeiro ou Falso: $-5\lt7\le12$?
2. Verdadeiro ou Falso: $-7\le-10\lt4$?
3. Verdadeiro ou Falso: $-2\le0\geq1$?
4. Verdadeiro ou Falso: $5\gt-3\geq-9$?
5. Verdadeiro ou Falso: $3\lt3\le5$?
6. Verdadeiro ou Falso: $9\gt1\lt5$?
7. Verdadeiro ou Falso: $3\lt8\le-2$?
8. Verdadeiro ou Falso: $-9\lt-4\le-2$?

Precisamos percorrer todas as quatro inequações simples para cada uma. Se a inequação for falsa, para simplificar, destacaremos apenas a única inequação que torna a inequação falsa.

1. Verdadeiro: $-5\lt7\le12$.
2. Falso: $-7\reject{\le}-10$.
3. Falso: $-2\reject{\ge}1$.
4. Verdadeiro: $5\gt-3\geq-9$.
5. Falso: $3\reject{\lt}3$.
6. Falso: $9\reject{\lt}5$.
7. Falso: $8\reject{\le}-2$.
8. Verdadeiro: $-9\lt-4\le-2$.

Como dica geral, nenhuma inequação de três partes (não trivial) pode ser verdadeira se os sinais de desigualdade não apontarem na mesma direção. Então, não importa quais sejam os números $a$, $b$ e $c$, tanto $a\lt b\geq c$ quanto $a\geq b \lt c$ não podem ser verdadeiros! Em breve você estará escrevendo inequações como $2\lt x \le 4$ e precisa ter certeza de verificar se sua resposta é viável. Você saberá que, se obtiver $2\gt x \le 4$ ou $2\lt x \geq 4$, algo deu errado no processo de resolução. A única exceção é que algo como $1\le1\geq1$ é verdadeiro porque $1=1=1$, embora isso não deva aparecer com muita frequência!

**Exemplo**

Escreva o conjunto solução da inequação composta.

$$
 -7\lt x\le 5 
$$

As soluções da inequação de três partes $-7\lt x\le 5$ são os números que estão presos entre $-7$ e 5, incluindo 5, mas não $-7$. Tenha em mente que existem infinitos números decimais e números irracionais que satisfazem essa inequação, como $-2,781828$ e $\pi$. Escreveremos esses números em notação de intervalos como $(-7,5]$ ou em notação de construção de conjuntos como $\{x\mid -7\lt x\le 5\}$.

**Exemplo**

Resolva a inequação composta.

$$
 4\le 9x+13\lt 20 
$$

$$
\begin{aligned}4&\le 9x+13\lt 20 \\ 4\subtractright{13}&\le 9x+13\subtractright{13}\lt 20\subtractright{13} \\ -9&\le 9x\lt 7 \\ \divideunder{-9}{9}&\le \divideunder{9x}{9}\lt \divideunder{7}{9} \\ -1&\le x\lt \frac{7}{9}\end{aligned}
$$

**Exemplo**

Resolva a inequação composta.

$$
 -13\lt 7-\frac{4}{3}x\le 15 
$$

$$
\begin{aligned}-13&\lt 7-\frac{4}{3}x\le15 \\ -13\multiplyright{3}&\lt \left(7-\frac{4}{3}x\right)\multiplyright{3}\le15\multiplyright{3} \\ -39&\lt 21-4x\le45 \\ -60&\lt -4x\le24 \\ \divideunder{-60}{-4}&\mathbin{\highlight{\gt}} \divideunder{-4x}{-4}\mathbin{\highlight{\ge}}\divideunder{24}{-4} \\ 15&\gt x\ge-6 \\ -6&\le x\lt 15\end{aligned}
$$

## Resolvendo Inequações com "E"

Aqui vamos lidar com o outro tipo de inequação composta: a variedade com "e".

**Observação**

Uma declaração com "e" significa que você precisa que ambas as inequações sejam verdadeiras simultaneamente. Em português, se você diz: "Eu preciso que Khaleem *e* Freja pintem a cerca", então a única maneira de você ficar satisfeito é se *ambas* as pessoas estiverem trabalhando simultaneamente na cerca. Essa afirmação de que ambas as coisas acontecem ao mesmo tempo deve lembrar muito nossa discussão sobre interseções no início desta seção. De fato, toda declaração com "e" resultará na interseção dos conjuntos solução das partes.

**Exemplo**

Resolva a inequação composta.

$$
4-2t\gt-2\quad\text{e}\quad3t+1\geq-2
$$

$$
\begin{aligned}4-2t&\gt -2&\text{e}&& 3t+1&\geq -2 \\ 4-2t\subtractright{4}&\gt -2\subtractright{4} &\text{e}&& 3t+1\subtractright{1}&\geq -2\subtractright{1} \\ -2t&\gt -6&\text{e}&& 3t&\geq -3 \\ \divideunder{-2t}{-2}& \mathbin{\highlight{\lt}} \divideunder{-6}{-2} &\text{e}&& \divideunder{3t}{3}&\geq \divideunder{-3}{3} \\ t&\lt 3&\text{e}&& t&\geq -1\end{aligned}
$$

O conjunto solução de $t\lt3$ é $(-\infty,3)$ e o conjunto solução de $t\geq-1$ é $[-1,\infty)$. Mostrado está um gráfico desses conjuntos solução.
Lembre-se de que um problema com "e" encontra a interseção dos conjuntos solução. A interseção encontra os valores de $t$ onde as duas linhas se sobrepõem, então a solução da inequação composta deve ser

$$
(-\infty,3)\cap[-1,\infty)=[-1,3)
$$

.

Terminamos o problema, mas, para fins de completude, vamos tentar "verificar" se nossa resposta é razoável.

- Primeiro, escolha um número dentro da nossa região solução e teste se ele torna ambas as inequações originais verdadeiras. Vamos escolher arbitrariamente $\highlight{1}$.
  $$
  \begin{aligned}4-2t&\gt -2&\text{e}&& 3t+1&\geq -2 \\ 4-2(\highlight{1})&\wonder{\gt} -2&\text{e}&& 3(\highlight{1})+1&\wonder{\geq} -2 \\ 2&\confirm{\gt} -2&\text{e}&& 4&\confirm{\geq} -2\end{aligned}
  $$
- Em seguida, escolha um valor fora do conjunto solução e teste se ele torna *pelo menos* uma das inequações falsa. Vamos escolher arbitrariamente $\highlight{4}$.
  $$
  \begin{aligned}4-2t&\gt -2&\text{e}&& 3t+1&\geq -2 \\ 4-2(\highlight{4})&\wonder{\gt} -2&\text{e}&& 3(\highlight{4})+1&\wonder{\geq} -2 \\ -4&\reject{\gt} -2&\text{e}&& 13&\confirm{\geq} -2\end{aligned}
  $$
  Como uma das inequações é falsa e esta é uma questão com "e", a inequação composta é falsa para esse valor, o que era esperado ao escolher um número fora do conjunto solução.
- Por último, devemos escolher um número que não é solução e que está no "outro lado" do conjunto solução. Vamos escolher arbitrariamente $\highlight{-2}$.
  $$
  \begin{aligned}4-2t&\gt -2&\text{e}&& 3t+1&\geq -2 \\ 4-2(\highlight{-2})&\wonder{\gt} -2&\text{e}&& 3(\highlight{-2})+1&\wonder{\geq} -2 \\ 8&\confirm{\gt} -2&\text{e}&& -5&\reject{\geq} -2\end{aligned}
  $$
  Novamente, como uma das inequações é falsa e esta é uma questão com "e", a inequação composta é falsa para $-2$.

Assim, números fora da região solução proposta tornam a inequação composta falsa, e números dentro da região tornam a inequação composta verdadeira. Verificamos nosso conjunto solução.

**Exercício**

Resolva a inequação composta.

$$
-6\ge 3x+3\quad\text{e}\quad3x+9\gt-6
$$

$$
\begin{aligned}-6&\ge 3x+3&\text{e}&& 3x+9&\gt -6 \\ -9&\ge 3x&\text{e}&& 3x&\gt -15 \\ -3&\ge x&\text{e}&& x&\gt -5 \\ \highlight{x}&\mathbin{\highlight{\le}}\highlight{-3}&\text{e}&& x&\gt -5\end{aligned}
$$

O conjunto solução de $x\le -3$ é $(-\infty,-3]$ e o conjunto solução de $x\gt-5$ é $(-5,\infty)$. Mostrado está um gráfico desses conjuntos solução em uma reta numérica.
Lembre-se de que declarações com "e" de inequações se tornam interseções dos conjuntos solução. Como as interseções se referem a onde os conjuntos se sobrepõem, e esses conjuntos se sobrepõem entre $-5$ (exclusive) e $-3$ (inclusive), diríamos

$$
(-\infty,-3]\cap(-5,\infty)=(-5,-3]
$$

.

## Aplicações de Inequações Compostas

**Exemplo**

O amigo de Raphael vai se casar e ele decidiu dar a eles alguns pratos da lista de presentes. Raphael não quer parecer mão-fechada, mas também não é um homem rico, então ele quer comprar "o suficiente", mas não "demais". Ele decidiu que definitivamente quer gastar pelo menos $$\$150$$ com seu amigo, mas menos de $$\$250$$. Cada prato custa $$\$21,70$$ e o frete em um pedido de qualquer tamanho será $$\$19,99$$. Dado seu orçamento, monte e resolva algebricamente uma inequação composta para descobrir quais são suas diferentes opções para o número de pratos que ele pode comprar.

Primeiro, devemos definir nossa variável. Seja $x$ o número de pratos que Raphael pode pagar. Em seguida, devemos escrever uma inequação composta que descreva essa situação. Neste caso, Raphael quer gastar entre $$\$150$$ e $$\$250$$ e, como ele está comprando $x$ pratos, o preço que ele pagará é $21,70x+19,99$. Tudo isso se traduz em uma inequação tripla

$$
 150 \lt 21,70x+19,99 \lt 250 
$$

Agora temos que resolver essa inequação da maneira usual.

$$
\begin{aligned}150 &\lt 21,70x+19,99 \lt 250 \\ 150\subtractright{19,99} &\lt 21,70x+19,99\subtractright{19,99} \lt 250\subtractright{19,99} \\ 130,01 &\lt 21,70x \lt 230,01 \\ \divideunder{130,01}{21,70} &\lt \divideunder{21,70x}{21,70} \lt \divideunder{230,01}{21,70} \\ 5,991 &\lt x \lt 10,6&\text{(observação: esses valores são aproximados)}\end{aligned}
$$

A interpretação dessa inequação é um pouco complicada. Lembre-se de que $x$ representa o número de pratos que Raphael pode pagar. Como você não pode comprar 5,991 pratos (os fabricantes geralmente só enviam quantidades inteiras de louças de mesa), sua compra mínima deve ser 6 pratos. Temos um problema semelhante com sua compra máxima: claramente ele não pode comprar 10,6 pratos. Então, devemos arredondar para cima ou para baixo? Se arredondássemos para cima, seriam 11 pratos e isso custaria $$\$21,70\cdot\highlight{11}+\$19,99=\$258,69$$, o que está fora do seu limite de preço. Portanto, devemos na verdade arredondar para *baixo* neste caso.

Em conclusão, Raphael deve comprar entre 6 e 10 pratos para seu amigo para permanecer dentro do seu orçamento.

**Exemplo**

O Laboratório Nacional de Oak Ridge, uma renomada instalação de pesquisa científica, compilou alguns dados sobre a eficiência de combustível de um carro híbrido de porte médio em relação à velocidade com que o carro foi dirigido. Um modelo para a eficiência de combustível $e(x)$ (em milhas por galão, $\text{milepergallon}$) a uma velocidade $x$ (em milhas por hora, $\text{mileperhour}$) é $e(x)=88-0,7x$.

1. Calcule e interprete $e(60)$ no contexto do problema.
2. Observe que este modelo só se aplica entre certas velocidades. A eficiência máxima de combustível para a qual esta fórmula se aplica é $55\,\text{milepergallon}$ e a eficiência mínima de combustível para a qual ela se aplica é $33\,\text{milepergallon}$. Monte e resolva algebricamente uma inequação composta para encontrar a faixa de velocidades para as quais este modelo se aplica.

1) Vamos calcular $e(60)$ primeiro.
   $$
   \begin{aligned}e(x)&=88-0,7x \\ e(\highlight{60})&=88-0,7(\highlight{60}) \\ &=46\end{aligned}
   $$
   Então, quando o carro híbrido viaja a uma velocidade de $60\,\text{mileperhour}$, ele tem uma eficiência de combustível de $46\,\text{milepergallon}$.
2) Neste caso, a eficiência mínima é $33\,\text{milepergallon}$ e a eficiência máxima é $55\,\text{milepergallon}$. Precisamos prender nossa fórmula entre esses dois valores para resolver as respectivas velocidades.
   $$
   \begin{aligned}33 &\lt 88-0,7x \lt 55 \\ 33\subtractright{88} &\lt 88-0,7x\subtractright{88} \lt 55\subtractright{88} \\ -55 &\lt -0,7x \lt -33 \\ \divideunder{-55}{-0,7} &\mathbin{\highlight{\gt}} \divideunder{-0,7x}{-0,7} \mathbin{\highlight{\gt}} \divideunder{-33}{-0,7} \\ 78,57 &\gt x \gt 47,14&\text{(observação: esses valores são aproximados)}\end{aligned}
   $$

Essa inequação diz que nosso modelo é aplicável quando a velocidade do carro está entre cerca de $47\,\text{mileperhour}$ e cerca de $79\,\text{mileperhour}$.

##

**Exercício**

Qual é a diferença entre uma "inequação" e uma "inequação composta"?

**Exercício**

Qual é a diferença entre uma união e uma interseção?

**Exercício**

Explique por que $-3\lt5\ge2$ não faz sentido matemático.

**Exercício**

Se você resolver uma inequação composta e sua simplificação final for "$x\gt7\text{ e }x\lt12$", quantas soluções há no seu conjunto solução? Como você escreveria essas soluções?

##
