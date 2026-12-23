> Conteúdo obtido de [Discrete Mathematics: An Open Introduction, 3e](https://discrete.openmathbooks.org/dmoi3/sec_recurrence.html) de Oscar Levin, CC BY-SA 4.0
##  Seção 2.4 Resolvendo Relações de Recorrência

######  Investigue!

Considere a relação de recorrência

\begin{equation*} a_n = 5a_{n-1} - 6a_{n-2}\text{.} \end{equation*} 

  1. Que sequência você obtém se as condições iniciais forem \(a_0 = 1\text{,}\) \(a_1 = 2\text{?}\) Dê uma fórmula fechada para essa sequência.



  2. Que sequência você obtém se as condições iniciais forem \(a_0 = 1\text{,}\) \(a_1 = 3\text{?}\) Dê uma fórmula fechada.



  3. E se \(a_0 = 2\) e \(a_1 = 5\text{?}\) Encontre uma fórmula fechada.





Vimos que muitas vezes é mais fácil encontrar definições recursivas do que fórmulas fechadas. Felizmente para nós, existem algumas técnicas para converter definições recursivas em fórmulas fechadas. Fazer isso é chamado de resolver uma relação de recorrência. Lembre-se de que a relação de recorrência é uma definição recursiva sem as condições iniciais. Por exemplo, a relação de recorrência da sequência de Fibonacci é \(F_n = F_{n-1} + F_{n-2}\text{.}\) (Isso, junto com as condições iniciais \(F_0 = 0\) e \(F_1 = 1\), dá toda a _definição_ recursiva da sequência.)


###  Exemplo 2.4.1.

Encontre uma relação de recorrência e as condições iniciais para \(1, 5, 17, 53, 161, 485\ldots\text{.}\)



Vamos tentar _resolver_ essas relações de recorrência. Com isso queremos dizer algo muito semelhante a resolver equações diferenciais: queremos encontrar uma função de \(n\) (uma fórmula fechada) que satisfaça a relação de recorrência, bem como a condição inicial. 2 

As relações de recorrência às vezes são chamadas de equações de diferenças, pois podem descrever a diferença entre termos, e isso destaca ainda mais a relação com as equações diferenciais.

Assim como nas equações diferenciais, encontrar uma solução pode ser complicado, mas verificar que a solução está correta é fácil. 


###  Exemplo 2.4.2.

Verifique que \(a_n = 2^n + 1\) é uma solução da relação de recorrência \(a_n = 2a_{n-1} - 1\) com \(a_1 = 3\text{.}\)



Às vezes podemos ser espertos e resolver uma relação de recorrência por inspeção. Geramos a sequência usando a relação de recorrência e acompanhamos o que estamos fazendo, para que possamos ver como pular direto para encontrar apenas o termo \(a_n\). Aqui estão dois exemplos de como você pode fazer isso.


Telescopagem refere-se ao fenômeno em que muitos termos de uma soma grande se cancelam, de modo que a soma “se telescopa”. Por exemplo:

\begin{equation*} (2 - 1) + (3 - 2) + (4 - 3) + \cdots + (100 - 99) + (101 - 100) = -1 + 101 \end{equation*} 

porque cada terceiro termo se parece com: \(2 + -2 = 0\text{,}\) e então \(3 + -3 = 0\) e assim por diante.


Podemos usar esse comportamento para resolver relações de recorrência. Aqui está um exemplo.


###  Exemplo 2.4.3.

Resolva a relação de recorrência \(a_n = a_{n-1} + n\) com termo inicial \(a_0 = 4\text{.}\)



O exemplo acima mostra uma maneira de resolver relações de recorrência da forma \(a_n = a_{n-1} + f(n)\), em que \(\sum_{k = 1}^n f(k)\) tem uma fórmula fechada conhecida. Se você reescrever a relação de recorrência como \(a_n - a_{n-1} = f(n)\text{,}\) e então somar todas as diferentes equações com \(n\) variando entre 1 e \(n\text{,}\) o lado esquerdo sempre dará \(a_n - a_0\text{.}\) O lado direito será \(\sum_{k = 1}^n f(k)\text{,}\) e é por isso que precisamos conhecer a fórmula fechada dessa soma.


No entanto, a telescopagem não nos ajudará com uma recursão como \(a_n = 3a_{n-1} + 2\), pois o lado esquerdo não se telescopa. Você terá \(-3a_{n-1}\) mas apenas um \(a_{n-1}\text{.}\) Ainda assim, podemos ser espertos se usarmos iteração.


Já vimos um exemplo de iteração quando encontramos a fórmula fechada para sequências aritméticas e geométricas. A ideia é _iterar_ o processo de encontrar o próximo termo, começando com a condição inicial conhecida, até chegarmos a \(a_n\text{.}\) Depois simplificamos. No exemplo da sequência aritmética, simplificamos multiplicando \(d\) pelo número de vezes que o somamos a \(a\) até chegar a \(a_n\text{,}\) para ir de \(a_n = a + d + d + d + \cdots + d\) a \(a_n = a + dn\text{.}\)


Para ver como isso funciona, vamos percorrer o mesmo exemplo que usamos para telescopagem, mas desta vez usando iteração.


###  Exemplo 2.4.4.

Use iteração para resolver a relação de recorrência \(a_n = a_{n-1} + n\) com \(a_0 = 4\text{.}\)



É claro que, neste caso, ainda precisávamos conhecer a fórmula da soma de \(1,\ldots,n\text{.}\) Vamos tentar a iteração com uma sequência para a qual a telescopagem não funciona.


###  Exemplo 2.4.5.

Resolva a relação de recorrência \(a_n = 3a_{n-1} + 2\) sujeita a \(a_0 = 1\text{.}\)



A iteração pode ser confusa, mas quando a relação de recorrência se refere a apenas um termo anterior (e talvez a alguma função de \(n\)), ela pode funcionar bem. No entanto, tentar iterar uma relação de recorrência como \(a_n = 2 a_{n-1} + 3 a_{n-2}\) será complicado demais. Precisaríamos acompanhar dois conjuntos de termos anteriores, cada um dos quais expresso por dois termos anteriores, e assim por diante. O comprimento da fórmula cresceria exponencialmente (dobrando a cada vez, na verdade). Felizmente, existe um método para resolver relações de recorrência que funciona muito bem em relações como essa.


###  Subseção A Técnica da Raiz Característica

Suponha que queiramos resolver uma relação de recorrência expressa como uma combinação dos dois termos anteriores, como \(a_n = a_{n-1} + 6a_{n-2}\text{.}\) Em outras palavras, queremos encontrar uma função de \(n\) que satisfaça \(a_n - a_{n-1} - 6a_{n-2} = 0\text{.}\) Agora a iteração é complicada demais, mas pense por um segundo no que aconteceria se _iterássemos_. Em cada passo, entre outras coisas, multiplicaríamos uma iteração anterior por 6. Assim, nossa fórmula fechada incluiria 6 multiplicado um certo número de vezes. Portanto, é razoável supor que a solução conterá partes que parecem geométricas. Talvez a solução assuma a forma \(r^n\) para alguma constante \(r\text{.}\)


O bom é que sabemos verificar se uma fórmula é realmente uma solução de uma relação de recorrência: basta substituí-la. O que acontece se substituirmos \(r^n\) na recursão acima? Obtemos

\begin{equation*} r^n - r^{n-1} - 6r^{n-2} = 0\text{.} \end{equation*} 


Agora resolvemos para \(r\text{:}\)

\begin{equation*} r^{n-2}(r^2 - r - 6) = 0\text{,} \end{equation*} 

então, fatorando, \(r = -2\) ou \(r = 3\) (ou \(r = 0\text{,}\) embora isso não nos ajude). Isso nos diz que \(a_n = (-2)^n\) é uma solução da relação de recorrência, assim como \(a_n = 3^n\text{.}\) Qual delas está correta? Ambas estão, a menos que especifiquemos as condições iniciais. Observe que também poderíamos ter \(a_n = (-2)^n + 3^n\text{.}\) Ou \(a_n = 7(-2)^n + 4\cdot 3^n\text{.}\) De fato, para quaisquer \(a\) e \(b\text{,}\) \(a_n = a(-2)^n + b 3^n\) é uma solução (tente substituir isso na relação de recorrência). Para encontrar os valores de \(a\) e \(b\text{,}\) use as condições iniciais.


Isso nos aponta na direção de uma técnica mais geral para resolver relações de recorrência. Observe que sempre poderemos colocar \(r^{n-2}\) em evidência, como fizemos acima. Então, na verdade, só nos importamos com a outra parte. Chamamos essa outra parte de equação característica da relação de recorrência. Estamos interessados em encontrar as raízes da equação característica, que são chamadas (surpresa) de raízes características.


#### Raízes Características.

Dada uma relação de recorrência \(a_n + \alpha a_{n-1} + \beta a_{n-2} = 0\text{,}\) o polinômio característico é 

\begin{equation*} x^2 + \alpha x + \beta \end{equation*} 

o que dá a equação característica: 

\begin{equation*} x^2 + \alpha x + \beta = 0\text{.} \end{equation*} 


Se \(r_1\) e \(r_2\) são duas raízes distintas do polinômio característico (isto é, soluções da equação característica), então a solução da relação de recorrência é

\begin{equation*} a_n = ar_1^n + br_2^n\text{,} \end{equation*} 

em que \(a\) e \(b\) são constantes determinadas pelas condições iniciais.



####  Exemplo 2.4.6.

Resolva a relação de recorrência \(a_n = 7a_{n-1} - 10 a_{n-2}\) com \(a_0 = 2\) e \(a_1 = 3\text{.}\)



Talvez a relação de recorrência mais famosa seja \(F_n = F_{n-1} + F_{n-2}\text{,}\) que, junto com as condições iniciais \(F_0 = 0\) e \(F_1= 1\), define a sequência de Fibonacci. Mas observe que este é precisamente o tipo de relação de recorrência na qual podemos usar a técnica da raiz característica. Quando você faz isso, a única coisa que muda é que a equação característica não se fatora, então você precisa usar a fórmula de Bhaskara para encontrar as raízes características. De fato, ao fazer isso, obtém-se o terceiro número irracional mais famoso, \(\varphi\text{,}\) a razão áurea. 


Antes de deixar a técnica da raiz característica, devemos pensar no que pode acontecer quando você resolve a equação característica. Temos um exemplo acima em que o polinômio característico tem duas raízes distintas. Essas raízes podem ser inteiras, ou talvez números irracionais (exigindo a fórmula de Bhaskara para encontrá-las). Nesses casos, sabemos como é a solução da relação de recorrência.


No entanto, é possível que o polinômio característico tenha apenas uma raiz. Isso pode acontecer se o polinômio característico se fatorar como \((x - r)^2\text{.}\) Ainda é verdade que \(r^n\) seria uma solução da relação de recorrência, mas não conseguiremos encontrar soluções para todas as condições iniciais usando a forma geral \(a_n = ar_1^n + br_2^n\text{,}\) já que não podemos distinguir entre \(r_1^n\) e \(r_2^n\text{.}\) Temos sorte, porém:


#### Técnica da Raiz Característica para Raízes Repetidas.

Suponha que a relação de recorrência \(a_n = \alpha a_{n-1} + \beta a_{n-2}\) tenha um polinômio característico com apenas uma raiz \(r\text{.}\) Então a solução da relação de recorrência é

\begin{equation*} a_n = ar^n + bnr^n \end{equation*} 

em que \(a\) e \(b\) são constantes determinadas pelas condições iniciais.



Observe o \(n\) extra em \(bnr^n\text{.}\) Isso nos permite resolver as constantes \(a\) e \(b\) a partir das condições iniciais.


####  Exemplo 2.4.7.

Resolva a relação de recorrência \(a_n = 6a_{n-1} - 9a_{n-2}\) com condições iniciais \(a_0 = 1\) e \(a_1 = 4\text{.}\)



Embora não consideremos exemplos mais complicados do que esses, esta técnica da raiz característica pode ser aplicada a relações de recorrência muito mais complicadas. Por exemplo, \(a_n = 2a_{n-1} + a_{n-2} - 3a_{n-3}\) tem polinômio característico \(x^3 - 2 x^2 - x + 3\text{.}\) Supondo que você veja como fatorar um polinômio desse grau 3 (ou maior), você pode facilmente encontrar as raízes características e, assim, resolver a relação de recorrência (a solução seria \(a_n = ar_1^n + br_2^n + cr_3^n\) se houvesse 3 raízes distintas). Também é possível que as raízes características sejam números complexos. 


No entanto, a técnica da raiz característica só é útil para resolver relações de recorrência em uma forma particular: \(a_n\) é dada como uma combinação linear de um certo número de termos anteriores. Essas relações de recorrência são chamadas de relações de recorrência lineares homogêneas com coeficientes constantes. O termo “homogêneas” refere-se ao fato de que não há termo adicional na relação de recorrência além de um múltiplo de termos \(a_j\). Por exemplo, \(a_n = 2a_{n-1} + 1\) é _não homogênea_ por causa da constante adicional 1. Existem métodos gerais para resolver tais coisas, mas não os consideraremos aqui, exceto pelo uso da telescopagem ou da iteração descritas acima.
