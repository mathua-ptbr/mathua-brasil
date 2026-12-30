> Conteúdo extraído de [Discrete Mathematics: An Open Introduction, 3e](https://discrete.openmathbooks.org/dmoi3/sec_addtops-numbth.html) por Oscar Levin, CC BY-SA 4.0
##  Seção 5.2 Introdução à Teoria dos Números

Temos usado os números naturais para resolver problemas. Esse era o conjunto de números certo para trabalhar em matemática discreta, porque sempre lidávamos com uma quantidade inteira de coisas. Os números naturais têm sido uma ferramenta. Vamos reservar um momento agora para inspecionar essa ferramenta. Que descobertas matemáticas podemos fazer _sobre_ os próprios números naturais?


Esta é a questão central da teoria dos números: um ramo enorme, antigo, complexo e, acima de tudo, belo da matemática. Historicamente, a teoria dos números era conhecida como a Rainha da Matemática e era muito mais um ramo da matemática _pura_, estudada por si mesma em vez de como meio para compreender aplicações do mundo real. Isso mudou nos últimos anos, no entanto, à medida que aplicações da teoria dos números foram descobertas. Provavelmente o exemplo mais conhecido disso é a criptografia RSA, um dos métodos usados para criptografar dados na internet. É a teoria dos números que torna isso possível.


Que tipos de perguntas pertencem ao domínio da teoria dos números? Aqui está um exemplo motivador. Lembre-se de que, em nosso estudo de indução, perguntamos:


> Quais valores de postagem podem ser feitos exatamente usando apenas selos de 5 centavos e 8 centavos?
> 
> 

Conseguimos provar que _qualquer_ valor maior que 27 centavos poderia ser feito. Você pode se perguntar o que aconteceria se mudássemos a denominação dos selos. E se, em vez disso, tivéssemos selos de 4 e 9 centavos? Haveria algum valor a partir do qual todos os valores seriam possíveis? Bem, novamente, poderíamos substituir dois selos de 4 centavos por um selo de 9 centavos, ou três selos de 9 centavos por sete selos de 4 centavos. Em cada caso, podemos criar um centavo a mais de postagem. Usar isso como o caso indutivo nos permitiria provar que qualquer valor de postagem maior que 23 centavos pode ser feito.


E se tivéssemos selos de 2 centavos e 4 centavos. Aqui parece menos promissor. Se pegarmos algum número de selos de 2 centavos e algum número de selos de 4 centavos, o que podemos dizer sobre o total? Ele poderia ser ímpar? Não parece.


_Por que_ 5 e 8 funcionam, 4 e 9 funcionam, mas 2 e 4 não funcionam? O que há de especial nesses números? Se eu lhe desse um par de números, você poderia me dizer imediatamente se eles funcionariam ou não? Responderemos a essas perguntas, e mais, depois de primeiro investigar algumas propriedades mais simples dos próprios números.


###  Subseção Divisibilidade

É fácil somar e multiplicar números naturais. Se estendermos nosso foco para todos os inteiros, então a subtração também é fácil (precisamos dos números negativos para podermos subtrair qualquer número de qualquer outro número, mesmo o maior do menor). A divisão é a primeira operação que apresenta um desafio. Se quiséssemos estender nosso conjunto de números para que qualquer divisão fosse possível (talvez excluindo a divisão por 0), precisaríamos olhar para os números racionais (o conjunto de todos os números que podem ser escritos como frações). Isso iria longe demais, então recusaremos essa opção.


Na verdade, é uma coisa boa que nem todo número possa ser dividido por outros números. Isso nos ajuda a entender a estrutura dos números naturais e abre a porta para muitas perguntas e aplicações interessantes.


Se dados números \(a\) e \(b\text{,}\) é possível que \(a \div b\) dê um número inteiro. Nesse caso, dizemos que \(b\) _divide_ \(a\text{,}\) em símbolos, escrevemos \(b \mid a\text{.}\) Se isso vale, então \(b\) é um divisor ou fator de \(a\text{,}\) e \(a\) é um múltiplo de \(b\text{.}\) Em outras palavras, se \(b \mid a\text{,}\) então \(a = bk\) para algum inteiro \(k\) (isto é, dizemos que \(a\) é algum múltiplo de \(b\)).


#### A Relação de Divisibilidade.

Dados inteiros \(m\) e \(n\text{,}\) dizemos “\(m\) divide \(n\)” e escrevemos

\begin{equation*} m \mid n \end{equation*} 

desde que \(n \div m\) seja um inteiro. Assim, as seguintes afirmações significam a mesma coisa:

  1. \(\displaystyle m \mid n\)


  2. \(n = mk\) para algum inteiro \(k\)


  3. \(m\) é um fator (ou divisor) de \(n\)


  4. \(n\) é um múltiplo de \(m\text{.}\)




Observe que \(m \mid n\) é uma afirmação. Ela é verdadeira ou falsa. Por outro lado, \(n \div m\) ou \(n/m\) é algum número. Se quisermos afirmar que \(n/m\) não é um inteiro, então \(m\) não divide \(n\text{,}\) podemos escrever \(m \nmid n\text{.}\)


####  Exemplo 5.2.1.

Decida se cada uma das afirmações abaixo é verdadeira ou falsa.

  1. \(\displaystyle 4 \mid 20\)


  2. \(\displaystyle 20 \mid 4\)


  3. \(\displaystyle 0 \mid 5\)


  4. \(\displaystyle 5 \mid 0\)


  5. \(\displaystyle 7 \mid 7\)


  6. \(\displaystyle 1 \mid 37\)


  7. \(\displaystyle -3 \mid 12\)


  8. \(\displaystyle 8 \mid 12\)


  9. \(\displaystyle 1642 \mid 136299\)




Este último exemplo levanta uma questão: como se poderia decidir se \(m \mid n\text{?}\) É claro que, se você tivesse uma calculadora confiável, poderia pedir a ela o valor de \(n \div m\text{.}\) Se ela retornar qualquer coisa que não seja um inteiro, você sabe que \(m \nmid n\text{.}\) Isso parece um pouco como trapaça, porém: não temos divisão, então deveríamos realmente usar a divisão para verificar a divisibilidade?


Embora não saibamos realmente como dividir, sabemos como multiplicar. Poderíamos tentar multiplicar \(m\) por números cada vez maiores até chegarmos perto de \(n\text{.}\) Quão perto? Bem, queremos ter certeza de que, se multiplicarmos \(m\) pelo próximo inteiro maior, ultrapassamos \(n\text{.}\)


Por exemplo, vamos tentar isso para decidir se \(1642 \mid 136299\text{.}\) Comece encontrando múltiplos de 1642:

\begin{equation*} 1642 \cdot 2 = 3284 \qquad 1642 \cdot 3 = 4926 \qquad 1642\cdot 4 = 6568 \qquad \cdots\text{.} \end{equation*} 


Todos esses são bem menores que 136299. Suponho que podemos avançar um pouco:

\begin{equation*} 1642 \cdot 50 = 82100 \qquad 1642 \cdot 80 = 131360 \qquad 1642 \cdot 85 = 139570\text{.} \end{equation*} 


Ah, então precisamos procurar em algum lugar entre 80 e 85. Tente 83:

\begin{equation*} 1642 \cdot 83 = 136286\text{.} \end{equation*} 


É o melhor que podemos fazer? Quão longe estamos do desejado 136299? Se subtrairmos, obtemos \(136299 - 136286 = 13\text{.}\) Então sabemos que não podemos ir até 84, isso será demais. Em outras palavras, descobrimos que

\begin{equation*} 136299 = 83 \cdot 1642 + 13\text{.} \end{equation*} 


Como \(13 \lt 1642\text{,}\) podemos agora dizer com segurança que \(1642 \nmid 136299\text{.}\)


Acontece que o processo que percorremos acima pode ser repetido para qualquer par de números. Podemos sempre escrever o número \(a\) como algum múltiplo do número \(b\) mais algum resto. Sabemos disso porque conhecemos a divisão com resto desde o ensino fundamental. Esta é apenas uma maneira de dizê-lo usando multiplicação. Devido à natureza procedimental que pode ser usada para encontrar o resto, esse fato é geralmente chamado de algoritmo da divisão:


#### O Algoritmo da Divisão.

Dados quaisquer dois inteiros \(a\) e \(b\text{,}\) podemos sempre encontrar um inteiro \(q\) tal que

\begin{equation*} a = qb + r \end{equation*} 

onde \(r\) é um inteiro que satisfaz \(0 \le r \lt |b|\)



A ideia é que podemos sempre tomar um múltiplo suficientemente grande de \(b\) para que o resto \(r\) seja o menor possível. Permitimos a possibilidade de \(r = 0\text{,}\) caso em que temos \(b \mid a\text{.}\)



###  Subseção Classes de Resto

O algoritmo da divisão nos diz que há apenas \(b\) restos possíveis ao dividir por \(b\text{.}\) Se fixarmos esse divisor, podemos agrupar os inteiros pelo resto. Cada grupo é chamado de classe de resto módulo \(b\) (ou às vezes classe residual).


####  Exemplo 5.2.2.

Descreva as classes de resto módulo \(5\text{.}\)



Observe que no exemplo acima, _todo_ inteiro está em exatamente uma classe de resto. A maneira técnica de dizer isso é que as classes de resto módulo \(b\) formam uma partição dos inteiros. 1 

É possível desenvolver uma teoria matemática de partições, provar afirmações sobre todas as partições em geral e então aplicar essas observações ao nosso caso aqui.

O fato mais importante sobre partições é que é possível definir uma relação de equivalência a partir de uma partição: esta é uma relação entre pares de números que age, em todos os aspectos importantes, como a relação “igual”. 2 

Novamente, existe uma teoria matemática de relações de equivalência que se aplica em muito mais situações do que a que examinamos aqui.


Deixando de lado toda a linguagem técnica divertida, a ideia é realmente simples. Se dois números pertencem à mesma classe de resto, então, de certa forma, eles são iguais. Isto é, eles são iguais _a menos da divisão por \(b\)_. No caso em que \(b = 5\) acima, os números 8 e \(23\text{,}\) embora não sejam o mesmo número, são iguais quando se trata de dividir por 5, porque ambos têm resto \(3\text{.}\)


Importa qual é o divisor: 8 e 23 são iguais a menos da divisão por \(5\text{,}\) mas não a menos da divisão por \(7\text{,}\) já que 8 tem resto 1 quando dividido por 7, enquanto 23 tem resto 2.


Com tudo isso em mente, vamos introduzir alguma notação. Queremos dizer que 8 e 23 são basicamente iguais, embora não sejam iguais. Seria errado dizer \(8 = 23\text{.}\) Em vez disso, escrevemos \(8 \equiv 23\text{.}\) Mas isso nem sempre é verdade. Funciona se estivermos pensando na divisão por 5, então precisamos denotar isso de alguma forma. O que realmente escreveremos é isto:

\begin{equation*} 8 \equiv 23 \pmod{5} \end{equation*} 

que se lê “8 é congruente a 23 módulo 5” (ou apenas “mod 5”). É claro que então poderíamos observar que

\begin{equation*} 8 \not\equiv 23 \pmod{7}\text{.} \end{equation*} 


#### Congruência Módulo \(n\).

Dizemos que \(a\) é congruente a \(b\) módulo \(n\), e escrevemos,

\begin{equation*} a \equiv b \pmod{n} \end{equation*} 

desde que \(a\) e \(b\) tenham o mesmo resto quando divididos por \(n\text{.}\) Em outras palavras, desde que \(a\) e \(b\) pertençam à mesma classe de resto módulo \(n\text{.}\)



Muitos livros definem congruência módulo \(n\) de forma ligeiramente diferente. Eles dizem que \(a \equiv b \pmod{n}\) se e somente se \(n \mid a-b\text{.}\) Em outras palavras, dois números são congruentes módulo \(n\text{,}\) se sua diferença é um múltiplo de \(n\text{.}\) Então qual definição está correta? Acontece que não importa: elas são equivalentes.


Para ver por quê, considere dois números \(a\) e \(b\) que são congruentes módulo \(n\text{.}\) Então \(a\) e \(b\) têm o mesmo resto quando divididos por \(n\text{.}\) Temos

\begin{equation*} a = q_1 n + r \qquad\qquad b = q_2 n + r\text{.} \end{equation*} 


Aqui os dois \(r\)'s são realmente o mesmo. Considere o que obtemos quando tomamos a diferença de \(a\) e \(b\text{:}\)

\begin{equation*} a-b = q_1n + r - (q_2n + r) = q_1n - q_2 n = (q_1-q_2)n\text{.} \end{equation*} 


Então \(a-b\) é um múltiplo de \(n\text{,}\) ou equivalentemente, \(n \mid a-b\text{.}\)


Por outro lado, se assumirmos primeiro que \(n \mid a-b\text{,}\) então \(a-b = kn\text{,}\) então considere o que acontece se dividirmos cada termo por \(n\text{.}\) Dividir \(a\) por \(n\) deixará algum resto, assim como dividir \(b\) por \(n\text{.}\) No entanto, dividir \(kn\) por \(n\) deixará resto 0. Então os restos do lado esquerdo devem se cancelar. Isto é, os restos devem ser os mesmos.


Assim temos:


#### Congruência e Divisibilidade.

Para quaisquer inteiros \(a\text{,}\) \(b\text{,}\) e \(n\text{,}\) temos

\begin{equation*} a \equiv b \pmod{n} \qquad \text{ se e somente se } \qquad n \mid (a-b)\text{.} \end{equation*} 



Também será útil alternar entre congruências e equações comuns. O fato acima ajuda nisso. Sabemos que \(a \equiv b \pmod{n}\) se e somente se \(n \mid a-b\text{,}\) se e somente se \(a-b = kn\) para algum inteiro \(k\text{.}\) Reorganizando essa equação, obtemos \(a = b + kn\text{.}\) Em outras palavras, se \(a\) e \(b\) são congruentes módulo \(n\text{,}\) então \(a\) é \(b\) mais algum múltiplo de \(n\text{.}\) Isso está de acordo com nossa observação anterior de que todos os números em uma determinada classe de resto são a mesma quantidade maiores que os múltiplos de \(n\text{.}\)


#### Congruência e Igualdade.

Para quaisquer inteiros \(a\text{,}\) \(b\text{,}\) e \(n\text{,}\) temos

\begin{equation*} a \equiv b \pmod{n} \qquad \text{ se e somente se } \qquad a = b + kn \mbox{ para algum inteiro } k \text{.} \end{equation*} 




###  Subseção Propriedades da Congruência

Dissemos anteriormente que a congruência módulo \(n\) se comporta, em muitos aspectos importantes, da mesma maneira que a igualdade. Especificamente, poderíamos provar que a congruência módulo \(n\) é uma relação de equivalência, o que exigiria verificar os três fatos a seguir:


#### Congruência Módulo \(n\) é uma Relação de Equivalência.

Dados quaisquer inteiros \(a\text{,}\) \(b\text{,}\) e \(c\text{,}\) e qualquer inteiro positivo \(n\text{,}\) valem o seguinte:


  1. \(a \equiv a \pmod{n}\text{.}\)


  2. Se \(a \equiv b \pmod{n}\) então \(b \equiv a \pmod{n}\text{.}\)



  3. Se \(a \equiv b \pmod{n}\) e \(b \equiv c \pmod{n}\text{,}\) então \(a \equiv c \pmod{n}\text{.}\)




Em outras palavras, a congruência módulo \(n\) é reflexiva, simétrica e transitiva, portanto é uma relação de equivalência.



Você deve reservar um minuto para se convencer de que cada uma das propriedades acima realmente vale para a congruência. Tente explicar cada uma usando tanto a definição por resto quanto a definição por divisibilidade.


A seguir, considere como a congruência se comporta ao fazer aritmética básica. Já sabemos que, se você subtrair dois números congruentes, o resultado será congruente a 0 (será um múltiplo de \(n\)). E se somarmos algo congruente a 1 com algo congruente a 2? Obteremos algo congruente a 3?


#### Congruência e Aritmética.

Suponha \(a \equiv b \pmod{n}\) e \(c \equiv d \pmod{n}\text{.}\) Então valem o seguinte:


  1. \(a+c \equiv b+d \pmod{n}\text{.}\)


  2. \(a-c \equiv b-d \pmod{n}\text{.}\)


  3. \(ac \equiv bd \pmod{n}\text{.}\)




Os fatos acima podem estar escritos de forma um pouco estranha, mas a ideia é simples. Se temos uma congruência verdadeira, e somamos a mesma coisa a ambos os lados, o resultado ainda é uma congruência verdadeira. Isso soa como se estivéssemos dizendo:


> Se \(a \equiv b \pmod{n}\) então \(a+c \equiv b+c \pmod{n}\text{.}\)
> 
> 

É claro que isso também é verdade, é o caso especial em que \(c = d\text{.}\) Mas o que temos funciona em maior generalidade. Pense na congruência como sendo “basicamente igual”. Se temos dois números que são basicamente iguais, e somamos basicamente a mesma coisa a ambos os lados, o resultado será basicamente igual.


Isso parece razoável. É realmente verdade? Vamos provar o primeiro fato:


#### Prova.

Suponha \(a \equiv b \pmod{n}\) e \(c \equiv d \pmod{n}\text{.}\) Isso significa que \(a = b + kn\) e \(c = d + jn\) para inteiros \(k\) e \(j\text{.}\) Some essas equações:

\begin{equation*} a+c = b+d + kn + jn\text{.} \end{equation*} 


Mas \(kn + jn = (k+j)n\text{,}\) que é apenas um múltiplo de \(n\text{.}\) Então \(a+c = b+d + (j+k)n\text{,}\) ou em outras palavras, \(a+c \equiv b+d \pmod{n}\)



Os outros dois fatos podem ser provados de maneira semelhante. 


Uma das consequências importantes desses fatos sobre congruências é que podemos basicamente substituir qualquer número em uma congruência por qualquer outro número ao qual ele seja congruente. Aqui estão alguns exemplos para ver como (e por que) isso funciona:


####  Exemplo 5.2.3.

Encontre o resto de 3491 dividido por \(9\text{.}\)



O exemplo acima deve convencê-lo de que o conhecido teste de divisibilidade por 9 é verdadeiro: a soma dos algarismos de um número é divisível por 9 se e somente se o número original é divisível por 9. Na verdade, agora sabemos algo mais: qualquer número é congruente à soma de seus algarismos, módulo 9. 3 

Isso funciona para 3 também, mas definitivamente não para qualquer módulo em geral.


Vamos tentar outro:


####  Exemplo 5.2.4.

Encontre o resto quando \(3^{123}\) é dividido por 7.



No exemplo acima, estamos usando o fato de que se \(a \equiv b \pmod n\text{,}\) então \(a^p \equiv b^p \pmod n\text{.}\) Isso é apenas aplicar a propriedade 3 várias vezes.


Até agora vimos como somar, subtrair e multiplicar com congruências. E quanto à divisão? Há uma razão pela qual esperamos para discuti-la. Acontece que não podemos simplesmente dividir. Em outras palavras, mesmo se \(ad \equiv bd \pmod n\text{,}\) não sabemos que \(a \equiv b \pmod n\text{.}\) Considere, por exemplo:

\begin{equation*} 18 \equiv 42 \pmod 8\text{.} \end{equation*} 


Isso é verdade. Agora 18 e 42 são ambos divisíveis por 6. No entanto,

\begin{equation*} 3 \not\equiv 7 \pmod 8\text{.} \end{equation*} 


Embora isso não funcione, observe que \(3 \equiv 7 \pmod 4\text{.}\) Não podemos dividir 8 por 6, mas podemos dividir 8 pelo máximo divisor comum de 8 e \(6\text{.}\) Isso sempre acontecerá?


Suponha \(ad \equiv bd \pmod n\text{.}\) Em outras palavras, temos \(ad = bd + kn\) para algum inteiro \(k\text{.}\) É claro que \(ad\) é divisível por \(d\text{,}\) assim como \(bd\text{.}\) Então \(kn\) também deve ser divisível por \(d\text{.}\) Agora, se \(n\) e \(d\) não têm fatores comuns (além de 1), então devemos ter \(d \mid k\text{.}\) Mas, em geral, se tentarmos dividir \(kn\) por \(d\text{,}\) não sabemos que obteremos um múltiplo inteiro de \(n\text{.}\) Parte do \(n\) pode ser dividida também. Para sermos seguros, vamos dividir o máximo de \(n\) que pudermos. Tome o maior fator comum de \(d\) e \(n\text{,}\) e cancele-o de \(n\text{.}\) O restante dos fatores de \(d\) virá de \(k\text{,}\) sem problema.


Chamaremos o maior fator comum de \(d\) e \(n\) de \(\gcd(d,n)\text{,}\) por _máximo divisor comum_. Em nosso exemplo acima, \(\gcd(6,8) = 2\text{,}\) já que o maior divisor comum a 6 e 8 é 2.


#### Congruência e Divisão.

Suponha \(ad \equiv bd \pmod n\text{.}\) Então \(a \equiv b \pmod{\frac{n}{\gcd(d,n)}}\text{.}\)


Se \(d\) e \(n\) não têm fatores comuns, então \(\gcd(d,n) = 1\text{,}\) então \(a \equiv b \pmod n\text{.}\)



####  Exemplo 5.2.5.

Simplifique as seguintes congruências usando divisão: (a) \(24 \equiv 39 \pmod 5\) e (b) \(24 \equiv 39 \pmod{15}\text{.}\)




###  Subseção Resolvendo Congruências

Agora que temos algumas regras algébricas para governar as relações de congruência, podemos tentar resolver uma incógnita em uma congruência. Por exemplo, existe um valor de \(x\) que satisfaz,

\begin{equation*} 3x + 2 \equiv 4 \pmod{5}\text{,} \end{equation*} 

e, se sim, qual é?


Neste exemplo, como o módulo é pequeno, poderíamos simplesmente testar todos os valores possíveis para \(x\text{.}\) Há realmente apenas 5 a considerar, já que qualquer inteiro que satisfizesse a congruência poderia ser substituído por qualquer outro inteiro ao qual fosse congruente módulo 5. Aqui, quando \(x = 4\) obtemos \(3x + 2 = 14\text{,}\) que é de fato congruente a 4 módulo 5. Isso significa que \(x = 9\) e \(x = 14\) e \(x = 19\) e assim por diante também serão soluções, porque, como vimos acima, substituir qualquer número em uma congruência por um número congruente não altera a veracidade da congruência.


Então, neste exemplo, basta calcular \(3x + 2\) para valores de \(x \in \\{0,1,2,3,4\\}\text{.}\) Isso dá 2, 5, 8, 11 e 14, respectivamente, dos quais apenas 14 é congruente a 4.


Vamos também ver como você poderia resolver isso usando nossas regras para a álgebra das congruências. Tal abordagem seria muito mais simples do que a tática de tentativa e erro se o módulo fosse maior. Primeiro, sabemos que podemos subtrair 2 de ambos os lados:

\begin{equation*} 3x \equiv 2 \pmod{5}\text{.} \end{equation*} 


Então, para dividir ambos os lados por 3, primeiro somamos 0 a ambos os lados. É claro que, no lado direito, queremos que esse 0 seja um 10 (sim, 10 é realmente 0, já que são congruentes módulo 5). Isso dá,

\begin{equation*} 3x \equiv 12 \pmod{5}\text{.} \end{equation*} 


Agora divida ambos os lados por 3. Como \(\gcd(3,5) = 1\text{,}\) não precisamos alterar o módulo:

\begin{equation*} x \equiv 4 \pmod{5}\text{.} \end{equation*} 


Observe que isso, na verdade, dá a _solução geral_: não apenas \(x = 4\text{,}\) mas \(x\) pode ser qualquer número congruente a 4. Podemos deixar assim, ou escrever “\(x = 4 + 5k\) para qualquer inteiro \(k\text{.}\)”


####  Exemplo 5.2.6.

Resolva as seguintes congruências para \(x\text{.}\)


  1. \(7x \equiv 12 \pmod{13}\text{.}\)


  2. \(84x - 38 \equiv 79 \pmod{15}\text{.}\)


  3. \(20x \equiv 23 \pmod{14}\text{.}\)




A última congruência acima ilustra a maneira pela qual as congruências podem não ter soluções. Poderíamos ter visto isso imediatamente, na verdade. Olhe para a congruência original:

\begin{equation*} 20x \equiv 23 \pmod{14}\text{.} \end{equation*} 


Se a escrevermos como uma equação, obtemos

\begin{equation*} 20x = 23 + 14k\text{,} \end{equation*} 

ou equivalentemente \(20x - 14k = 23\text{.}\) Podemos ver facilmente que não haverá solução para essa equação em inteiros. O lado esquerdo será sempre par, mas o lado direito é ímpar. Um problema semelhante ocorreria se o lado direito fosse divisível por _qualquer_ número pelo qual o lado esquerdo não fosse.


Então, em geral, dada a congruência

\begin{equation*} ax \equiv b \pmod{n}\text{,} \end{equation*} 

se \(a\) e \(n\) são divisíveis por um número pelo qual \(b\) não é divisível, então não haverá soluções. Na verdade, só precisamos verificar um divisor de \(a\) e \(n\text{:}\) o máximo divisor comum. Assim, uma maneira mais compacta de dizer isso é:


#### Congruências sem soluções.

Se \(\gcd(a,n) \nmid b\text{,}\) então \(ax \equiv b \pmod{n}\) não tem soluções.




###  Subseção Resolvendo Equações Diofantinas Lineares

A matemática discreta lida com quantidades inteiras de coisas. Então, quando queremos resolver equações, geralmente estamos procurando soluções _inteiras_. Equações que se destinam a ter apenas soluções inteiras foram estudadas pela primeira vez no século III pelo matemático grego Diofanto de Alexandria e, por isso, são chamadas de _equações diofantinas_. Provavelmente o exemplo mais famoso de uma equação diofantina é \(a^2 + b^2 = c^2\text{.}\) As soluções inteiras dessa equação são chamadas de ternos pitagóricos. Em geral, resolver equações diofantinas é difícil (na verdade, não há provavelmente nenhum algoritmo geral para decidir se uma equação diofantina tem solução, um resultado conhecido como Teorema de Matiyasevich). Restringiremos nosso foco às equações diofantinas _lineares_, que são consideravelmente mais fáceis de trabalhar.


#### Equações Diofantinas.

Uma equação em duas ou mais variáveis é chamada de equação diofantina se apenas soluções inteiras são de interesse. Uma equação diofantina linear tem a forma \(a_1x_1 + a_2x_2 + \cdots + a_nx_n = b\) para constantes \(a_1,\ldots, a_n, b\text{.}\)


Uma solução de uma equação diofantina é uma solução da equação composta apenas por inteiros.



Temos as ferramentas de que precisamos para resolver equações diofantinas lineares. Consideraremos, como exemplo principal, a equação

\begin{equation*} 51x + 87y = 123\text{.} \end{equation*} 


A estratégia geral será converter a equação em uma congruência e então resolver essa congruência. 4 

Certamente esta não é a única maneira de proceder. Uma técnica mais comum seria aplicar o algoritmo de Euclides. Nosso caminho pode ser um pouco mais rápido e é apresentado aqui principalmente por variedade.

Vamos trabalhar este exemplo específico para ver como isso pode funcionar.


Primeiro, verifique se talvez não haja soluções porque um divisor de 51 e 87 não é um divisor de \(123\text{.}\) Na verdade, só precisamos verificar se \(\gcd(51, 87) \mid 123\text{.}\) Esse máximo divisor comum é 3, e sim \(3 \mid 123\text{.}\) Neste ponto, podemos também fatorar esse máximo divisor comum. Então, em vez disso, resolveremos:

\begin{equation*} 17x + 29y = 41\text{.} \end{equation*} 


Agora observe que, se houver soluções, então, para aqueles valores de \(x\) e \(y\text{,}\) os dois lados da equação devem ter o mesmo resto entre si, não importa por qual número dividamos. Em particular, se dividirmos ambos os lados por 17, devemos obter o mesmo resto. Assim, podemos escrever com segurança

\begin{equation*} 17x + 29y \equiv 41 \pmod{17}\text{.} \end{equation*} 


Escolhemos 17 porque \(17x\) terá resto 0. Isso nos permitirá reduzir a congruência a apenas uma variável. Poderíamos também ter passado para uma congruência módulo 29, embora geralmente haja uma boa razão para selecionar a escolha menor, pois isso nos permitirá reduzir o outro coeficiente. No nosso caso, reduzimos a congruência da seguinte forma:

\begin{equation*} \begin{aligned}17x + 29y \amp \equiv 41 \pmod{17} \\\ 0x + 12y \amp \equiv 7 \pmod{17} \\\ 12 y \amp \equiv 24 \pmod{17} \\\ y \amp \equiv 2 \pmod{17}. \end{aligned} \end{equation*} 


Agora, neste ponto, sabemos que \(y = 2 + 17k\) funcionará para qualquer inteiro \(k\text{.}\) Se não cometemos um erro, devemos poder substituir isso de volta em nossa equação diofantina original para encontrar \(x\text{:}\)

\begin{equation*} \begin{aligned}17x + 29(2 + 17k) \amp = 41\\\ 17x \amp = -17 - 29\cdot 17k\\\ x \amp = -1-29k. \end{aligned} \end{equation*} 


Agora encontramos todas as soluções da equação diofantina. Para cada \(k\text{,}\) \(x = -1-29k\) e \(y = 2 + 17k\) satisfarão a equação. Poderíamos verificar isso em alguns casos. Se \(k = 0\text{,}\) a solução é \((-1,2)\text{,}\) e sim, \(-17 + 2\cdot 29 = 41\text{.}\) Se \(k = 3\text{,}\) a solução é \((-88, 53)\text{.}\) Se \(k = -2\text{,}\) obtemos \((57, -32)\text{.}\)


Para resumir esse processo, para resolver \(ax + by = c\text{,}\) nós,


  1. Dividimos ambos os lados da equação por \(\gcd(a,b)\) (se isso não deixar o lado direito como um inteiro, não há soluções). Vamos supor que \(ax + by = c\) já foi reduzida dessa forma.



  2. Escolhemos o menor entre \(a\) e \(b\) (aqui, suponha que seja \(b\)), e convertemos para uma congruência módulo \(b\text{:}\)

\begin{equation*} ax + by \equiv c \pmod{b}\text{.} \end{equation*} 

Isso se reduzirá a uma congruência com uma variável, \(x\text{:}\)

\begin{equation*} ax \equiv c \pmod{b}\text{.} \end{equation*} 



  3. Resolvemos a congruência como fizemos na seção anterior. Escrevemos sua solução como uma equação, tal como,

\begin{equation*} x = n + kb\text{.} \end{equation*} 



  4. Substituímos isso na equação diofantina original e resolvemos para \(y\text{.}\)



  5. Se quisermos conhecer soluções em um intervalo específico (por exemplo, \(0 \le x, y \le 20\)), escolhemos diferentes valores de \(k\) até termos todas as soluções necessárias.




Aqui está outro exemplo:


####  Exemplo 5.2.7.

Como você pode fazer $6,37 usando apenas selos de 5 centavos e 8 centavos? Qual é o menor e o maior número de selos que você poderia usar?



Usando este método, desde que você consiga resolver congruências lineares em uma variável, você pode resolver equações diofantinas lineares de duas variáveis. Há momentos, porém, em que resolver a congruência linear dá muito trabalho. Por exemplo, suponha que você precise resolver,

\begin{equation*} 13x \equiv 6 \pmod{51}\text{.} \end{equation*} 


Você _poderia_ continuar somando 51 ao lado direito até obter um múltiplo de 13: Você obteria 57, 108, 159, 210, 261, 312, e 312 é o primeiro desses que é divisível por 13. Isso funciona, mas dá realmente muito trabalho. Em vez disso, poderíamos converter _de volta_ para uma equação diofantina:

\begin{equation*} 13x = 6 + 51k\text{.} \end{equation*} 


Agora resolva _esta_ como fizemos nesta seção. Escreva-a como uma congruência módulo 13:

\begin{equation*} \begin{aligned}0 \amp \equiv 6 + 51k \pmod{13}\\\ -12k \amp \equiv 6 \pmod{13}\\\ 2k \amp \equiv -1 \pmod{13}\\\ 2k \amp \equiv 12 \pmod{13}\\\ k \amp \equiv 6 \pmod{13}. \end{aligned} \end{equation*} 

então \(k = 6 + 13j\text{.}\) Agora volte e descubra \(x\text{:}\)

\begin{equation*} \begin{aligned}13x \amp = 6 + 51(6+13j)\\\ x \amp = 24 + 51j. \end{aligned} \end{equation*} 


É claro que você pode fazer essa alternância entre congruências e equações diofantinas quantas vezes quiser. Se você usasse _apenas_ essa técnica, estaria essencialmente replicando o algoritmo de Euclides, uma maneira mais padrão de resolver equações diofantinas.
