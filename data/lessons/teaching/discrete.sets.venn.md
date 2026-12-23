> Conteúdo obtido de [Discrete Mathematics: An Open Introduction, 3rd ed](https://discrete.openmathbooks.org/dmoi3/sec_intro-sets.html) por Oscar Levin, CC BY-SA 4.0

# Diagramas de Venn

##  Seção 0.3 Conjuntos

Os objetos mais fundamentais que usaremos em nossos estudos (e, na verdade, em toda a matemática) são os _conjuntos_. Muito do que se segue pode ser revisão, mas é muito importante que você domine a linguagem da teoria dos conjuntos. A maior parte da notação que usamos abaixo é padrão, embora algumas coisas possam ser um pouco diferentes do que você já viu antes.

Para nós, um conjunto será simplesmente uma coleção não ordenada de objetos. Dois exemplos: poderíamos considerar o conjunto de todos os atores que interpretaram _O Doutor_ em _Doctor Who_, ou o conjunto dos números naturais entre 1 e 10, inclusive. No primeiro caso, Tom Baker é um elemento (ou membro) do conjunto, enquanto Idris Elba, entre muitos outros, não é um elemento do conjunto. Além disso, os dois exemplos são de conjuntos diferentes. Dois conjuntos são iguais exatamente quando contêm exatamente os mesmos elementos. Por exemplo, o conjunto que contém todas as vogais da declaração de independência é precisamente o mesmo conjunto que o conjunto das vogais da palavra "questionably" (a saber, todas elas); não nos importamos com a ordem ou com repetições, apenas se o elemento está no conjunto ou não.

###  Subseção Notação

Precisamos de alguma notação para facilitar a conversa sobre conjuntos. Considere,

$$
A = \{1, 2, 3\}\text{.}
$$

Lê-se: "\(A\) é o conjunto que contém os elementos 1, 2 e 3." Usamos chaves "\(\{,~~ \}\)" para delimitar os elementos de um conjunto. Mais um pouco de notação:

$$
a \in \{a, b, c\}\text{.}
$$

O símbolo "\(\in\)" lê-se "está em" ou "é um elemento de". Assim, o acima significa que \(a\) é um elemento do conjunto que contém as letras \(a\text{,}\) \(b\text{,}\) e \(c\text{.}\) Observe que essa é uma afirmação verdadeira. Também seria verdadeiro dizer que \(d\) não está nesse conjunto:

$$
d \not\in \{a, b, c\}\text{.}
$$

Fique atento: escrevemos "\(x \in A\)" quando queremos expressar que um dos elementos do conjunto \(A\) é \(x\text{.}\) Por exemplo, considere o conjunto,

$$
A = \{1, b, \{x, y, z\}, \emptyset\}\text{.}
$$

Esse é um conjunto estranho, sem dúvida. Ele contém quatro elementos: o número 1, a letra b, o conjunto \(\{x,y,z\}\text{,}\) e o conjunto vazio \(\emptyset = \{ \}\text{,}\) o conjunto que não contém elementos. \(x\) está em \(A\text{?}\) A resposta é não. Nenhum dos quatro elementos de \(A\) é a letra \(x\text{,}\) então devemos concluir que \(x \notin A\text{.}\) De modo semelhante, considere o conjunto \(B = \{1,b\}\text{.}\) Ainda que os elementos de \(B\) sejam elementos de \(A\text{,}\) não podemos dizer que o _conjunto_ \(B\) seja um dos elementos de \(A\text{.}\) Portanto \(B \notin A\text{.}\) (Em breve veremos que \(B\) é um _subconjunto_ de \(A\text{,}\) mas isso é diferente de ser um _elemento_ de \(A\text{.}\))

Descrevemos os conjuntos acima listando seus elementos. Às vezes isso é difícil de fazer, especialmente quando há muitos elementos no conjunto (talvez infinitos). Por exemplo, se quisermos que \(A\) seja o conjunto de todos os números naturais pares, poderíamos escrever,

$$
A = \{0, 2, 4, 6, \ldots\}\text{,}
$$

mas isso é um pouco impreciso. Uma forma melhor seria

$$
A = \{x \in \N \st \exists n\in \N ( x = 2 n)\}\text{.}
$$

Vamos examinar isso com cuidado. Primeiro, há alguns símbolos novos para digerir: "\(\N\)" é o símbolo geralmente usado para denotar os números naturais, que tomaremos como o conjunto \(\{0, 1, 2, 3, \ldots\}\text{.}\) Em seguida, os dois-pontos, ":", leem-se _tal que_ ; eles separam os elementos que estão no conjunto da condição que os elementos do conjunto devem satisfazer. Juntando tudo, leríamos o conjunto como: "o conjunto de todos os \(x\) nos números naturais, tal que existe algum \(n\) nos números naturais para o qual \(x\) é o dobro de \(n\text{.}\)" Em outras palavras, o conjunto de todos os números naturais que são pares. Aqui está outra forma de escrever o mesmo conjunto.

$$
A = \{x \in \N \st x\text{ é par} \}\text{.}
$$

Observação: às vezes os matemáticos usam \(|\) ou \(\backepsilon\) para o símbolo de "tal que" em vez dos dois-pontos. Além disso, há uma divisão bastante equilibrada entre os matemáticos sobre se 0 é um elemento dos números naturais, então tome cuidado com isso.

Essa notação costuma ser chamada de notação de construção de conjuntos. Ela nos diz como _construir_ um conjunto, informando precisamente a condição que os elementos devem satisfazer para ter acesso (a condição é a afirmação lógica após o símbolo "\(\st\)"). Ler e compreender conjuntos escritos dessa forma exige prática. Aqui estão mais alguns exemplos:

####  Exemplo 0.3.1.

Descreva cada um dos conjuntos a seguir tanto em palavras quanto listando elementos suficientes para se ver o padrão.

  1. \(\{x \st x + 3 \in \N\}\text{.}\)

  2. \(\{x \in \N \st x + 3 \in \N\}\text{.}\)

  3. \(\{x \st x \in \N \vee -x \in \N\}\text{.}\)

  4. \(\{x \st x \in \N \wedge -x \in \N\}\text{.}\)

Há também uma variação sutil na notação de construção de conjuntos. Embora a condição seja geralmente dada após o "tal que", às vezes ela fica escondida na primeira parte. Aqui está um exemplo.

####  Exemplo 0.3.2.

Liste alguns elementos dos conjuntos abaixo e descreva-os em palavras. O conjunto \(\Z\) é o conjunto dos números inteiros; números inteiros positivos e negativos.

  1. \(\displaystyle A = \{x \in \Z \st x^2 \in \N\}\)

  2. \(\displaystyle B = \{x^2 \st x \in \N\}\)

Já temos bastante notação, e ainda há mais. Abaixo está uma tabela útil de símbolos. Alguns deles serão discutidos com mais detalhes à medida que avançarmos.

#### Conjuntos especiais.

\(\emptyset\)

O conjunto vazio é o conjunto que não contém elementos.

\(\mathcal{U}\)

O conjunto universo é o conjunto de todos os elementos.

\(\N\)

O conjunto dos números naturais. Isto é, \(\N = \{0, 1, 2, 3\ldots\}\text{.}\)

\(\Z\)

O conjunto dos números inteiros. Isto é, \(\Z = \{\ldots, -2, -1, 0, 1, 2, 3, \ldots\}\text{.}\)

\(\Q\)

O conjunto dos números racionais.

\(\R\)

O conjunto dos números reais.

\(\pow(A)\)

O conjunto das partes de qualquer conjunto \(A\) é o conjunto de todos os subconjuntos de \(A\text{.}\)

#### Notação de Teoria dos Conjuntos.

\(\{, \}\)

Usamos essas chaves para delimitar os elementos de um conjunto. Assim, \(\{1,2,3\}\) é o conjunto que contém 1, 2 e 3.

\(\st\)

\(\{x \st x > 2\}\) é o conjunto de todos os \(x\) tais que \(x\) é maior que 2.

\(\in\)

\(2 \in \{1,2,3\}\) afirma que 2 é um elemento do conjunto \(\{1,2,3\}\text{.}\)

\(\not\in\)

\(4 \notin \{1,2,3\}\) porque 4 não é um elemento do conjunto \(\{1,2,3\}\text{.}\)

\(\subseteq\)

\(A \subseteq B\) afirma que \(A\) é um subconjunto de \(B\): todo elemento de \(A\) também é um elemento de \(B\text{.}\)

\(\subset\)

\(A \subset B\) afirma que \(A\) é um subconjunto próprio de \(B\): todo elemento de \(A\) também é um elemento de \(B\text{,}\) mas \(A \ne B\text{.}\)

\(\cap\)

\(A \cap B\) é a interseção de \(A\) e \(B\): o conjunto que contém todos os elementos que são elementos tanto de \(A\) quanto de \(B\text{.}\)

\(\cup\)

\(A \cup B\) é a união de \(A\) e \(B\): é o conjunto que contém todos os elementos que são elementos de \(A\) ou de \(B\) ou de ambos.

\(\times\)

\(A \times B\) é o produto cartesiano de \(A\) e \(B\): o conjunto de todos os pares ordenados \((a,b)\) com \(a \in A\) e \(b \in B\text{.}\)

\(\setminus\)

\(A \setminus B\) é a diferença de conjuntos entre \(A\) e \(B\): o conjunto que contém todos os elementos de \(A\) que não são elementos de \(B\text{.}\)

\(\bar{A}\)

O complemento de \(A\) é o conjunto de tudo que não é elemento de \(A\text{.}\)

\(\card{A}\)

A cardinalidade (ou tamanho) de \(A\) é o número de elementos em \(A\text{.}\)

######  Investigue!

  1. Encontre a cardinalidade de cada conjunto abaixo.

     1. \(A = \{3,4,\ldots, 15\}\text{.}\)

     2. \(B = \{n \in \N \st 2 \lt n \le 200\}\text{.}\)

     3. \(C = \{n \le 100 \st n \in \N \wedge \exists m \in \N (n = 2m+1)\}\text{.}\)

  2. Encontre dois conjuntos \(A\) e \(B\) para os quais \(|A| = 5\text{,}\) \(|B| = 6\text{,}\) e \(|A\cup B| = 9\text{.}\) Quanto é \(|A \cap B|\text{?}\)

  3. Encontre conjuntos \(A\) e \(B\) com \(|A| = |B|\) tais que \(|A\cup B| = 7\) e \(|A \cap B| = 3\text{.}\) Quanto é \(|A|\text{?}\)

  4. Seja \(A = \{1,2,\ldots, 10\}\text{.}\) Defina \(\mathcal{B}_2 = \{B \subseteq A \st |B| = 2\}\text{.}\) Encontre \(|\mathcal{B}_2|\text{.}\)

  5. Para quaisquer conjuntos \(A\) e \(B\text{,}\) defina \(AB = \{ab \st a\in A \wedge b \in B\}\text{.}\) Se \(A = \{1,2\}\) e \(B = \{2,3,4\}\text{,}\) quanto é \(|AB|\text{?}\) Quanto é \(|A \times B|\text{?}\)

###  Subseção Relações entre Conjuntos

Já dissemos o que significa dois conjuntos serem iguais: eles têm exatamente os mesmos elementos. Assim, por exemplo,

$$
\{1, 2, 3\} = \{2, 1, 3\}\text{.}
$$

(Lembre-se, a ordem em que os elementos são escritos não importa.) Além disso,

$$
\{1, 2, 3\} = \{1, 1+1, 1+1+1\} = \{I, II, III\} = \{1, 2, 3, 1+2\}
$$

já que todas essas são formas de escrever o conjunto que contém os três primeiros inteiros positivos (como os escrevemos não importa, apenas o que eles são).

E quanto aos conjuntos \(A = \{1, 2, 3\}\) e \(B = \{1, 2, 3, 4\}\text{?}\) Claramente \(A \ne B\text{,}\) mas observe que todo elemento de \(A\) também é um elemento de \(B\text{.}\) Por causa disso, dizemos que \(A\) é um _subconjunto_ de \(B\text{,}\) ou em símbolos \(A \subset B\) ou \(A \subseteq B\text{.}\) Ambos os símbolos leem-se "é um subconjunto de". A diferença é que às vezes queremos dizer que \(A\) é igual a \(B\) ou é um subconjunto de \(B\text{,}\) caso em que usamos \(\subseteq\text{.}\) Isso é análogo à diferença entre \(\lt\) e \(\le\text{.}\)

####  Exemplo 0.3.3.

Seja \(A = \{1, 2, 3, 4, 5, 6\}\text{,}\) \(B = \{2, 4, 6\}\text{,}\) \(C = \{1, 2, 3\}\) e \(D = \{7, 8, 9\}\text{.}\) Determine quais das afirmações a seguir são verdadeiras, falsas ou sem sentido.

  1. \(A \subset B\text{.}\)

  2. \(B \subset A\text{.}\)

  3. \(B \in C\text{.}\)

  4. \(\emptyset \in A\text{.}\)

  5. \(\emptyset \subset A\text{.}\)

  6. \(A \lt D\text{.}\)

  7. \(3 \in C\text{.}\)

  8. \(3 \subset C\text{.}\)

  9. \(\{3\} \subset C\text{.}\)

No exemplo acima, \(B\) é um subconjunto de \(A\text{.}\) Você pode se perguntar quais outros conjuntos são subconjuntos de \(A\text{.}\) Se você reunir todos esses subconjuntos de \(A\) em um novo conjunto, obtém um conjunto de conjuntos. Chamamos o conjunto de todos os subconjuntos de \(A\) de conjunto das partes de \(A\text{,}\) e o escrevemos \(\pow(A)\text{.}\)

####  Exemplo 0.3.4.

Seja \(A = \{1,2,3\}\text{.}\) Encontre \(\pow(A)\text{.}\)

Outra forma de comparar conjuntos é pelo seu _tamanho_. Observe que, no exemplo acima, \(A\) tem 6 elementos e \(B\text{,}\) \(C\) e \(D\) têm todos 3 elementos. O tamanho de um conjunto é chamado de cardinalidade do conjunto. Escreveríamos \(|A| = 6\text{,}\) \(|B| = 3\text{,}\) e assim por diante. Para conjuntos que têm um número finito de elementos, a cardinalidade do conjunto é simplesmente o número de elementos no conjunto. Observe que a cardinalidade de \(\{ 1, 2, 3, 2, 1\}\) é 3. Não contamos repetições (de fato, \(\{1, 2, 3, 2, 1\}\) é exatamente o mesmo conjunto que \(\{1, 2, 3\}\)). Existem conjuntos com cardinalidade infinita, como \(\N\text{,}\) o conjunto dos números racionais (escrito \(\mathbb Q\)), o conjunto dos números naturais pares e o conjunto dos números reais (\(\mathbb R\)). É possível distinguir entre diferentes cardinalidades infinitas, mas isso está além do escopo deste texto. Para nós, um conjunto será ou infinito, ou finito; se for finito, podemos determinar sua cardinalidade contando os elementos.

####  Exemplo 0.3.5.

  1. Encontre a cardinalidade de \(A = \{23, 24, \ldots, 37, 38\}\text{.}\)

  2. Encontre a cardinalidade de \(B = \{1, \{2, 3, 4\}, \emptyset\}\text{.}\)

  3. Se \(C = \{1,2,3\}\text{,}\) qual é a cardinalidade de \(\pow(C)\text{?}\)

###  Subseção Operações com Conjuntos

É possível somar dois conjuntos? Não exatamente, porém há algo semelhante. Se quisermos combinar dois conjuntos para obter a coleção de objetos que estão em um ou no outro conjunto, podemos tomar a união dos dois conjuntos. Simbolicamente,

$$
C = A \cup B\text{,}
$$

lê-se, "\(C\) é a união de \(A\) e \(B\text{,}\)" significa que os elementos de \(C\) são exatamente os elementos que são um elemento de \(A\) ou um elemento de \(B\) (ou um elemento de ambos). Por exemplo, se \(A = \{1, 2, 3\}\) e \(B = \{2, 3, 4\}\text{,}\) então \(A \cup B = \{1, 2, 3, 4\}\text{.}\)

A outra operação comum com conjuntos é a interseção. Escrevemos,

$$
C = A \cap B
$$

e dizemos, "\(C\) é a interseção de \(A\) e \(B\text{,}\)" quando os elementos em \(C\) são precisamente aqueles que estão tanto em \(A\) quanto em \(B\text{.}\) Então, se \(A = \{1, 2, 3\}\) e \(B = \{2, 3, 4\}\text{,}\) então \(A \cap B = \{2, 3\}\text{.}\)

Frequentemente, ao lidar com conjuntos, teremos alguma noção do que é "tudo". Talvez estejamos interessados apenas nos números naturais. Nesse caso, diríamos que nosso universo é \(\N\text{.}\) Às vezes denotamos esse universo por \(\mathcal{U}\text{.}\) Dado esse contexto, podemos querer falar de todos os elementos que _não_ estão em um determinado conjunto. Dizemos que \(B\) é o complemento de \(A\text{,}\) e escrevemos,

$$
B = \bar A
$$

quando \(B\) contém todo elemento não contido em \(A\text{.}\) Assim, se nosso universo é \(\{1, 2,\ldots, 9, 10\}\text{,}\) e \(A = \{2, 3, 5, 7\}\text{,}\) então \(\bar A = \{1, 4, 6, 8, 9,10\}\text{.}\)

É claro que podemos realizar mais de uma operação ao mesmo tempo. Por exemplo, considere

$$
A \cap \bar B\text{.}
$$

Esse é o conjunto de todos os elementos que são tanto elementos de \(A\) quanto não são elementos de \(B\text{.}\) O que fizemos? Começamos com \(A\) e removemos todos os elementos que estavam em \(B\text{.}\) Outra forma de escrever isso é a diferença de conjuntos:

$$
A \cap \bar B = A \setminus B\text{.}
$$

É importante lembrar que essas operações (união, interseção, complemento e diferença) sobre conjuntos produzem outros conjuntos. Não as confunda com os símbolos da seção anterior (elemento de e subconjunto de). \(A \cap B\) é um conjunto, enquanto \(A \subseteq B\) é verdadeiro ou falso. Essa é a mesma diferença que existe entre \(3 + 2\) (que é um número) e \(3 \le 2\) (que é falso).

####  Exemplo 0.3.6.

Seja \(A = \{1, 2, 3, 4, 5, 6\}\text{,}\) \(B = \{2, 4, 6\}\text{,}\) \(C = \{1, 2, 3\}\) e \(D = \{7, 8, 9\}\text{.}\) Se o universo é \(\mathcal{U} = \{1, 2, \ldots, 10\}\text{,}\) encontre:

  1. \(A \cup B\text{.}\)

  2. \(A \cap B\text{.}\)

  3. \(B \cap C\text{.}\)

  4. \(A \cap D\text{.}\)

  5. \(\bar{B \cup C}\text{.}\)

  6. \(A \setminus B\text{.}\)

  7. \((D \cap \bar C) \cup \bar{A \cap B}\text{.}\)

  8. \(\emptyset \cup C\text{.}\)

  9. \(\emptyset \cap C\text{.}\)

Ter uma notação como essa é útil. Frequentemente queremos adicionar ou remover elementos de conjuntos, e nossa notação nos permite fazer isso com precisão.

####  Exemplo 0.3.7.

Se \(A = \{1,2,3\}\text{,}\) então podemos descrever o conjunto que obtemos ao adicionar o número 4 como \(A \cup \{4\}\text{.}\) Se quisermos expressar o conjunto que obtemos ao remover o número 2 de \(A\text{,}\) podemos fazer isso escrevendo \(A \setminus \{2\}\text{.}\)

Cuidado, porém. Se você adiciona um elemento ao conjunto, obtém um novo conjunto! Então você teria \(B = A \cup \{4\}\) e então diria corretamente que \(B\) contém 4, mas \(A\) não.

Você pode notar que os símbolos de união e interseção se assemelham um pouco aos símbolos lógicos de "ou" e "e". Isso não é por acaso. O que significa \(x\) ser um elemento de \(A\cup B\text{?}\) Significa que \(x\) é um elemento de \(A\) _ou_ \(x\) é um elemento de \(B\) (ou ambos). Isto é,

$$
x \in A \cup B \qquad \iff \qquad x \in A \vee x \in B\text{.}
$$

De modo semelhante,

$$
x \in A \cap B \qquad \iff \qquad x \in A \wedge x \in B\text{.}
$$

Além disso,

$$
x \in \bar A \qquad \iff \qquad \neg (x \in A)\text{.}
$$

o que diz que \(x\) é um elemento do complemento de \(A\) se \(x\) não é um elemento de \(A\text{.}\)

Há mais uma forma de combinar conjuntos que será útil para nós: o produto cartesiano, \(A \times B\text{.}\) Isso soa sofisticado, mas não é nada que você já não tenha visto antes. Quando você faz o gráfico de uma função em cálculo, você o faz no plano cartesiano. Esse é o conjunto de todos os pares ordenados de números reais \((x,y)\text{.}\) Podemos fazer isso para _qualquer_ par de conjuntos, não apenas para os números reais com eles mesmos.

Dito de outra forma, \(A \times B = \{(a,b) \st a \in A \wedge b \in B\}\text{.}\) A primeira coordenada vem do primeiro conjunto e a segunda coordenada vem do segundo conjunto. Às vezes queremos tomar o produto cartesiano de um conjunto com ele mesmo, e isso é perfeitamente possível: \(A \times A = \{(a,b) \st a, b \in A\}\) (podemos também escrever \(A^2\) para esse conjunto). Observe que em \(A \times A\text{,}\) ainda queremos _todos_ os pares ordenados, não apenas aqueles em que a primeira e a segunda coordenada são iguais. Também podemos tomar produtos de 3 ou mais conjuntos, obtendo triplas ordenadas, ou quádruplas, e assim por diante.

####  Exemplo 0.3.8.

Seja \(A = \{1,2\}\) e \(B = \{3,4,5\}\text{.}\) Encontre \(A \times B\) e \(A \times A\text{.}\) Quantos elementos você espera que haja em \(B \times B\text{?}\)

###  Subseção Diagramas de Venn

Há uma ferramenta visual muito útil que podemos usar para representar operações com conjuntos. Um diagrama de Venn exibe conjuntos como círculos que se intersectam. Podemos sombrear a região da qual estamos falando quando realizamos uma operação. Também podemos representar a cardinalidade de um determinado conjunto colocando o número na região correspondente.

Cada círculo representa um conjunto. O retângulo que contém os círculos representa o universo. Para representar combinações desses conjuntos, sombreamos a região correspondente. Por exemplo, poderíamos desenhar \(A \cap B\) como:

Aqui está uma representação de \(A \cap \bar B\text{,}\) ou equivalentemente \(A \setminus B\text{:}\)

Um exemplo mais complicado é \((B \cap C) \cup (C \cap \bar A)\text{,}\) como visto abaixo.

Observe que as regiões sombreadas acima também poderiam ser obtidas de outra forma. Poderíamos ter começado com todo o \(C\text{,}\) depois excluído a região onde \(C\) e \(A\) se sobrepõem fora de \(B\text{.}\) Essa região é \((A \cap C) \cap \bar B\text{.}\) Assim, o diagrama de Venn acima também representa \(C \cap \bar{\left((A\cap C)\cap \bar B\right)}\text{.}\) Então, usando apenas a figura, determinamos que

$$
(B \cap C) \cup (C \cap \bar A) = C \cap \bar{\left((A\cap C)\cap \bar B\right)}\text{.}
$$
