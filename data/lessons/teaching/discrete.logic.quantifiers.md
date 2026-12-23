> Conteúdo extraído de [Discrete Mathematics: An Open Introduction, 3rd ed](https://discrete.openmathbooks.org/dmoi3/sec_intro-statements.html) de Oscar Levin, CC BY-SA 4.0

# Predicados e Quantificadores

##  Seção 0.2 Sentenças Matemáticas

######  Investigue!

Enquanto caminha por uma floresta fictícia, você encontra três trolls guardando uma ponte. Cada um é ou um _cavaleiro_, que sempre diz a verdade, ou um _trapaceiro_, que sempre mente. Os trolls não deixarão você passar até que você identifique corretamente cada um como cavaleiro ou trapaceiro. Cada troll faz uma única afirmação:

> Troll 1: Se eu sou um trapaceiro, então há exatamente dois cavaleiros aqui.
>
> Troll 2: O Troll 1 está mentindo.
>
> Troll 3: Ou somos todos trapaceiros ou pelo menos um de nós é um cavaleiro.

Qual troll é qual?

Para _fazer_ matemática, precisamos ser capazes de _falar_ e _escrever_ sobre matemática. Talvez sua experiência com matemática até agora tenha envolvido principalmente encontrar respostas para problemas. À medida que avançamos em direção a uma matemática mais avançada e abstrata, a escrita desempenhará um papel mais proeminente no processo matemático.

A comunicação em matemática exige mais precisão do que muitas outras disciplinas e, portanto, devemos dedicar algumas páginas aqui para considerar os blocos de construção básicos: as _sentenças matemáticas_.

###  Subseção Sentenças Atômicas e Moleculares

Uma sentença é qualquer frase declarativa que seja verdadeira ou falsa. Uma sentença é atômica se não puder ser dividida em sentenças menores; caso contrário, é chamada de molecular.

####  Exemplo 0.2.1.

Estas são sentenças (na verdade, sentenças _atômicas_):

  * Números de telefone nos EUA têm 10 dígitos.

  * A lua é feita de queijo.

  * 42 é um quadrado perfeito.

  * Todo número par maior que 2 pode ser expresso como a soma de dois primos.

  * \(\displaystyle 3+7 = 12\)

E estas não são sentenças:

  * Você gostaria de um pouco de bolo?

  * A soma de dois quadrados.

  * \(1+3+5+7+\cdots+2n+1\text{.}\)

  * Vá para o seu quarto!

  * \(\displaystyle 3+x = 12\)

A razão pela qual a frase “\(3 + x = 12\)” não é uma sentença é que ela contém uma variável. Dependendo do valor de \(x\), a frase é verdadeira ou falsa, mas no momento não é nem uma coisa nem outra. Uma maneira de transformar a _frase_ em uma _sentença_ é especificar o valor da variável de alguma forma. Isso poderia ser feito especificando uma substituição específica, por exemplo, “\(3+x = 12\) onde \(x = 9\text{,}\)” que é uma sentença verdadeira. Ou você poderia _capturar_ a variável livre _quantificando_ sobre ela, como em, “para todos os valores de \(x\text{,}\) \(3+x = 12\text{,}\)” que é falsa. Discutiremos quantificadores com mais detalhes no final desta seção.

Você pode construir sentenças mais complicadas (moleculares) a partir de sentenças mais simples (atômicas ou moleculares) usando conectivos lógicos. Por exemplo, esta é uma sentença molecular:

> Números de telefone nos EUA têm 10 dígitos e 42 é um quadrado perfeito.

Observe que podemos decompor isso em duas sentenças menores. As duas sentenças mais curtas estão _conectadas_ por um “e”. Consideraremos 5 conectivos: “e” (Sam é um homem e Chris é uma mulher), “ou” (Sam é um homem ou Chris é uma mulher), “se…, então…” (se Sam é um homem, então Chris é uma mulher), “se e somente se” (Sam é um homem se e somente se Chris é uma mulher), e “não” (Sam não é um homem). Os quatro primeiros são chamados de conectivos binários (porque conectam duas sentenças), enquanto “não” é um exemplo de conectivo unário (já que se aplica a uma única sentença).

Essas sentenças moleculares são, é claro, ainda sentenças, então devem ser verdadeiras ou falsas. A observação absolutamente fundamental aqui é que o valor-verdade que a sentença molecular assume é completamente determinado pelo tipo de conectivo e pelos valores-verdade das partes. Não precisamos saber o que as partes realmente dizem, apenas se essas partes são verdadeiras ou falsas. Então, para analisar conectivos lógicos, é suficiente considerar variáveis proposicionais (às vezes chamadas de variáveis _sentenciais_), geralmente letras maiúsculas no meio do alfabeto: \(P, Q, R, S, \ldots\text{.}\) Pensamos nelas como representando sentenças (geralmente atômicas), mas há apenas dois _valores_ que as variáveis podem assumir: verdadeiro ou falso. 1

Em programação de computadores, deveríamos chamar tais variáveis de variáveis booleanas.

Também temos símbolos para os conectivos lógicos: \(\wedge\text{,}\) \(\vee\text{,}\) \(\imp\text{,}\) \(\iff\text{,}\) \(\neg\text{.}\)

#### Conectivos Lógicos.

  * \(P \wedge Q\) é lido como “\(P\) e \(Q\text{,}\)” e chamado de conjunção.

  * \(P \vee Q\) é lido como “\(P\) ou \(Q\text{,}\)” e chamado de disjunção.

  * \(P \imp Q\) é lido como “se \(P\) então \(Q\text{,}\)” e chamado de implicação ou condicional.

  * \(P \iff Q\) é lido como “\(P\) se e somente se \(Q\text{,}\)” e chamado de bicondicional.

  * \(\neg P\) é lido como “não \(P\text{,}\)” e chamado de negação.

O valor-verdade de uma sentença é determinado pelo(s) valor(es)-verdade de sua(s) parte(s), dependendo dos conectivos:

#### Condições de Verdade para Conectivos.

  * \(P \wedge Q\) é verdadeira quando tanto \(P\) quanto \(Q\) são verdadeiras.

  * \(P \vee Q\) é verdadeira quando \(P\) ou \(Q\) ou ambas são verdadeiras.

  * \(P \imp Q\) é verdadeira quando \(P\) é falsa ou \(Q\) é verdadeira ou ambas.

  * \(P \iff Q\) é verdadeira quando \(P\) e \(Q\) são ambas verdadeiras, ou ambas falsas.

  * \(\neg P\) é verdadeira quando \(P\) é falsa.

Observe que, para nós, _ou_ é o ou inclusivo (e não o às vezes usado _ou exclusivo_), significando que \(P \vee Q\) é de fato verdadeira quando tanto \(P\) quanto \(Q\) são verdadeiras. Quanto aos outros conectivos, “e” se comporta como você esperaria, assim como a negação. O bicondicional (se e somente se) pode parecer um pouco estranho, mas você deve pensar nisso como dizendo que as duas partes das sentenças são _equivalentes_ no sentido de que têm o mesmo valor-verdade. Isso deixa apenas o condicional \(P \imp Q\), que tem um significado ligeiramente diferente em matemática do que no uso comum. No entanto, as implicações são tão comuns e úteis em matemática que devemos desenvolver fluência em seu uso e, como tal, elas merecem sua própria subseção.

###  Subseção Implicações

#### Implicações.

Uma implicação ou condicional é uma sentença molecular da forma

$$
P \imp Q
$$

onde \(P\) e \(Q\) são sentenças. Dizemos que

  * \(P\) é a hipótese (ou antecedente).

  * \(Q\) é a conclusão (ou consequente).

Uma implicação é _verdadeira_ desde que \(P\) seja falsa ou \(Q\) seja verdadeira (ou ambas), e _falsa_ caso contrário. Em particular, a única maneira de \(P \imp Q\) ser falsa é que \(P\) seja verdadeira _e_ \(Q\) seja falsa.

Facilmente o tipo mais comum de sentença em matemática é a implicação. Mesmo sentenças que à primeira vista não parecem ter essa forma escondem uma implicação em seu cerne. Considere o _Teorema de Pitágoras_. Muitos calouros universitários citariam esse teorema como “\(a^2 + b^2 = c^2\text{.}\)” Isso não está absolutamente correto. Por um lado, isso não é uma sentença, pois tem três variáveis. Talvez eles impliquem que isso deveria ser verdadeiro para quaisquer valores das variáveis? Então \(1^2 + 5^2 = 2^2\text{???}\) Como podemos corrigir isso? Bem, a equação é verdadeira desde que \(a\) e \(b\) sejam os catetos de um triângulo retângulo e \(c\) seja a hipotenusa. Em outras palavras:

> _Se_ \(a\) e \(b\) são os catetos de um triângulo retângulo com hipotenusa \(c\text{,}\) _então_ \(a^2 + b^2 = c^2\text{.}\)

Esta é uma maneira razoável de pensar sobre implicações: nossa afirmação é que a conclusão (parte do “então”) é verdadeira, mas sob a suposição de que a hipótese (parte do “se”) é verdadeira. Não fazemos nenhuma afirmação sobre a conclusão em situações em que a hipótese é falsa. 2

No entanto, observe que, no caso do Teorema de Pitágoras, também é o caso que _se_ \(a^2 + b^2 = c^2\text{,}\) _então_ \(a\) e \(b\) são os catetos de um triângulo retângulo com hipotenusa \(c\text{.}\) Então poderíamos também ter expressado esse teorema como um bicondicional: “\(a\) e \(b\) são os catetos de um triângulo retângulo com hipotenusa \(c\) _se e somente se_ \(a^2 + b^2 = c^2\text{.}\)”

Ainda assim, é importante lembrar que uma implicação é uma sentença e, portanto, é verdadeira ou falsa. O valor-verdade da implicação é determinado pelos valores-verdade de suas duas partes. Para concordar com o uso acima, dizemos que uma implicação é verdadeira ou quando a hipótese é falsa, ou quando a conclusão é verdadeira. Isso deixa apenas uma maneira de uma implicação ser falsa: quando a hipótese é verdadeira e a conclusão é falsa.

####  Exemplo 0.2.2.

Considere a sentença:

> Se Bob tirar 90 na prova final, então Bob passará na disciplina.

Esta é definitivamente uma implicação: \(P\) é a sentença “Bob tira 90 na prova final,” e \(Q\) é a sentença “Bob passará na disciplina.”

Suponha que eu tenha feito essa afirmação a Bob. Em que circunstâncias seria justo me chamar de mentiroso? E se Bob realmente tirou 90 na prova final e passou na disciplina? Então eu não menti; minha sentença é verdadeira. No entanto, se Bob tirou 90 na prova final e não passou na disciplina, então eu menti, tornando a sentença falsa. O caso complicado é este: e se Bob não tirou 90 na prova final? Talvez ele passe na disciplina, talvez não. Eu menti em qualquer um dos casos? Acho que não. Nesses dois últimos casos, \(P\) era falsa, e a sentença \(P \imp Q\) era verdadeira. No primeiro caso, \(Q\) era verdadeira, e \(P \imp Q\) também. Então \(P \imp Q\) é verdadeira quando \(P\) é falsa ou \(Q\) é verdadeira.

Só para deixar claro, embora às vezes leiamos \(P \imp Q\) como “\(P\) _implica_ \(Q\)”, não estamos insistindo que exista alguma relação causal entre as sentenças \(P\) e \(Q\text{.}\) Em particular, se você afirma que \(P \imp Q\) é _falsa_, você não está dizendo que \(P\) não implica \(Q\text{,}\) mas sim que \(P\) é verdadeira e \(Q\) é falsa.

####  Exemplo 0.2.3.

Decida quais das seguintes sentenças são verdadeiras e quais são falsas. Explique brevemente.

  1. Se \(1=1\text{,}\) então a maioria dos cavalos tem 4 patas.

  2. Se \(0=1\text{,}\) então \(1=1\text{.}\)

  3. Se 8 é um número primo, então o 7624º dígito de \(\pi\) é um 8.

  4. Se o 7624º dígito de \(\pi\) é um 8, então \(2+2 = 4\text{.}\)

É importante entender as condições sob as quais uma implicação é verdadeira não apenas para decidir se uma sentença matemática é verdadeira, mas para _provar_ que ela é. As provas podem parecer assustadoras (especialmente se você teve uma experiência ruim com geometria no ensino médio), mas tudo o que realmente estamos fazendo é explicar (com muito cuidado) por que uma sentença é verdadeira. Se você entende as condições de verdade para uma implicação, você já tem o esboço de uma prova.

#### Provas Diretas de Implicações.

Para provar uma implicação \(P \imp Q\text{,}\) é suficiente supor \(P\) e, a partir disso, deduzir \(Q\text{.}\)

Talvez uma maneira melhor de dizer isso seja que, para provar diretamente uma sentença da forma \(P \imp Q\), você deve explicar por que \(Q\) é verdadeira, mas você _pode_ supor que \(P\) é verdadeira primeiro. Afinal, você só se importa se \(Q\) é verdadeira no caso em que \(P\) também é.

Existem outras técnicas para provar sentenças (implicações e outras) que encontraremos ao longo de nossos estudos, e novas técnicas de prova são descobertas o tempo todo. A prova direta é o estilo de prova mais fácil e elegante e tem a vantagem de que tal prova frequentemente faz um ótimo trabalho ao explicar _por que_ a sentença é verdadeira.

####  Exemplo 0.2.4.

Prove: Se dois números \(a\) e \(b\) são pares, então sua soma \(a+b\) é par.

Esse tipo de argumento aparece fora da matemática também. Se você alguma vez se pegou começando um argumento com “hipoteticamente, vamos supor que…,” então você tentou uma prova direta da conclusão desejada.

Uma implicação é uma maneira de expressar uma relação entre duas sentenças. Muitas vezes é interessante perguntar se existem outras relações entre as sentenças. Aqui introduzimos alguma linguagem comum para abordar essa questão.

#### Recíproca e Contrapositiva.

  * A recíproca de uma implicação \(P \imp Q\) é a implicação \(Q \imp P\text{.}\) A recíproca NÃO é logicamente equivalente à implicação original. Ou seja, se a recíproca de uma implicação é verdadeira é independente da verdade da implicação.

  * A contrapositiva de uma implicação \(P \imp Q\) é a sentença \(\neg Q \imp \neg P\text{.}\) Uma implicação e sua contrapositiva são logicamente equivalentes (ambas são verdadeiras ou ambas são falsas).

A matemática está transbordando de exemplos de implicações verdadeiras que têm recíproca falsa. Se um número maior que 2 é primo, então esse número é ímpar. No entanto, só porque um número é ímpar não significa que ele seja primo. Se uma forma é um quadrado, então ela é um retângulo. Mas é falso que se uma forma é um retângulo, então ela é um quadrado.

No entanto, às vezes a recíproca de uma sentença verdadeira também é verdadeira. Por exemplo, o teorema de Pitágoras tem uma recíproca verdadeira: se \(a^2 + b^2 = c^2\text{,}\) então o triângulo com lados \(a\text{,}\) \(b\text{,}\) e \(c\) é um triângulo _retângulo_. Sempre que você encontra uma implicação em matemática, é sempre razoável perguntar se a recíproca é verdadeira.

A contrapositiva, por outro lado, sempre tem o mesmo valor-verdade que sua implicação original. Isso pode ser muito útil para decidir se uma implicação é verdadeira: muitas vezes é mais fácil analisar a contrapositiva.

####  Exemplo 0.2.5.

Verdadeiro ou falso: Se você tirar quaisquer nove cartas de baralho de um baralho comum, então você terá pelo menos três cartas todas do mesmo naipe. A recíproca é verdadeira?

Entender recíprocas e contrapositivas pode ajudar a entender implicações e seus valores-verdade:

####  Exemplo 0.2.6.

Suponha que eu diga a Sue que, se ela tirar 93% na prova final, então ela obterá um A na disciplina. Assumindo que o que eu disse é verdade, o que você pode concluir nos seguintes casos:

  1. Sue tira 93% na prova final.

  2. Sue obtém um A na disciplina.

  3. Sue não tira 93% na prova final.

  4. Sue não obtém um A na disciplina.

Como dissemos acima, uma implicação não é logicamente equivalente à sua recíproca, mas é possível que tanto a implicação quanto sua recíproca sejam verdadeiras. Nesse caso, quando tanto \(P \imp Q\) quanto \(Q \imp P\) são verdadeiras, dizemos que \(P\) e \(Q\) são equivalentes e escrevemos \(P \iff Q\text{.}\) Este é o bicondicional que mencionamos anteriormente.

#### Se e somente se.

> \(P \iff Q\) é logicamente equivalente a \((P \imp Q) \wedge (Q \imp P)\text{.}\)

Exemplo: Dado um número inteiro \(n\text{,}\) é verdade que \(n\) é par se e somente se \(n^2\) é par. Ou seja, se \(n\) é par, então \(n^2\) é par, bem como a recíproca: se \(n^2\) é par, então \(n\) é par.

Você pode pensar em sentenças “se e somente se” como tendo duas partes: uma implicação e sua recíproca. Podemos dizer que uma é a parte do “se”, e a outra é a parte do “somente se”. Também às vezes dizemos que sentenças “se e somente se” têm duas direções: uma direção para frente \((P \imp Q)\) e uma direção para trás (\(P \leftarrow Q\text{,}\) que na verdade é apenas uma notação descuidada para \(Q \imp P\)).

Vamos pensar um pouco sobre qual parte é qual. \(P \imp Q\) é a parte do “se” ou a parte do “somente se”? Considere um exemplo.

####  Exemplo 0.2.7.

Suponha que seja verdade que eu canto se e somente se estou no chuveiro. Sabemos que isso significa tanto que, se eu canto, então estou no chuveiro, quanto a recíproca, que, se estou no chuveiro, então eu canto. Seja \(P\) a sentença, “Eu canto,” e \(Q\) seja, “Estou no chuveiro.” Então \(P \imp Q\) é a sentença “se eu canto, então estou no chuveiro.” Qual parte da sentença se e somente se é esta?

O que realmente estamos perguntando é o significado de “Eu canto _se_ estou no chuveiro” e “Eu canto _somente se_ estou no chuveiro.” Quando a primeira (a parte do “se”) é _falsa_? Quando estou no chuveiro mas não canto. Essa é a mesma condição de ser falsa que a sentença “se estou no chuveiro, então eu canto.” Então a parte do “se” é \(Q \imp P\text{.}\) Por outro lado, dizer “Eu canto somente se estou no chuveiro” é equivalente a dizer “se eu canto, então estou no chuveiro,” então a parte do “somente se” é \(P \imp Q\text{.}\)

Não é terrivelmente importante saber qual parte é a do “se” ou a do “somente se”, mas isso ilustra algo muito, muito importante: _há muitas maneiras de enunciar uma implicação!_

####  Exemplo 0.2.8.

Reformule a implicação, “se eu sonho, então estou dormindo” da maior quantidade possível de maneiras diferentes. Depois faça o mesmo para a recíproca.

Esperamos que você concorde com o exemplo acima. Incluímos as versões “necessário e suficiente” porque essas são comuns ao discutir matemática. De fato, vamos concordar de uma vez por todas o que elas significam.

#### Necessário e Suficiente.

  * “\(P\) é necessário para \(Q\)” significa \(Q \imp P\text{.}\)

  * “\(P\) é suficiente para \(Q\)” significa \(P \imp Q\text{.}\)

  * Se \(P\) é necessário e suficiente para \(Q\text{,}\) então \(P \iff Q\text{.}\)

Para ser honesto, tenho dificuldade com isso se não for muito cuidadoso. Acho útil manter um exemplo padrão para referência.

####  Exemplo 0.2.9.

Lembre-se do cálculo: se uma função é diferenciável em um ponto \(c\text{,}\) então ela é contínua em \(c\text{,}\) mas a recíproca dessa sentença não é verdadeira (por exemplo, \(f(x) = |x|\) no ponto 0). Reafirme esse fato usando a linguagem de “necessário e suficiente”.

Pensar sobre a necessidade e a suficiência de condições também pode ajudar ao escrever provas e justificar conclusões. Se você quer estabelecer algum fato matemático, é útil pensar quais outros fatos _seriam suficientes_ (seriam suficientes) para provar seu fato. Se você tem uma suposição, pense sobre o que também deve ser necessário se essa hipótese for verdadeira.

###  Subseção Predicados e Quantificadores

######  Investigue!

Considere as sentenças abaixo. Decida se alguma é equivalente a outra, ou se alguma implica alguma outra.

  1. Você pode enganar algumas pessoas o tempo todo.

  2. Você pode enganar todo mundo algumas vezes.

  3. Você pode sempre enganar algumas pessoas.

  4. Às vezes você pode enganar todo mundo.

Seria bom usar variáveis em nossas sentenças matemáticas. Por exemplo, suponha que quiséssemos afirmar que, se \(n\) é primo, então \(n+7\) não é primo. Isso se parece com uma implicação. Eu gostaria de escrever algo como

$$
P(n) \imp \neg P(n+7)
$$

onde \(P(n)\) significa “\(n\) é primo.” Mas isso não está bem certo. Por um lado, porque essa sentença tem uma variável livre (isto é, uma variável sobre a qual não especificamos nada), ela não é uma sentença. Uma sentença que contém variáveis é chamada de predicado.

Agora, se substituirmos um valor específico para \(n\text{,}\) obtemos uma sentença. De fato, acontece que, não importa qual valor substituamos para \(n\text{,}\) obtemos uma implicação verdadeira neste caso. O que realmente queremos dizer é que _para todos_ os valores de \(n\text{,}\) se \(n\) é primo, então \(n+7\) não é. Precisamos _quantificar_ a variável.

Embora existam muitos tipos de _quantificadores_ em português (por exemplo, muitos, poucos, a maioria, etc.), em matemática, na maior parte, ficamos com dois: existencial e universal.

#### Quantificadores Universal e Existencial.

O quantificador existencial é \(\exists\) e é lido como “existe” ou “há.” Por exemplo,

$$
\exists x (x \lt 0)
$$

afirma que existe um número menor que 0.

O quantificador universal é \(\forall\) e é lido como “para todo” ou “todo.” Por exemplo,

$$
\forall x (x \ge 0)
$$

afirma que todo número é maior ou igual a 0.

Como com todas as sentenças matemáticas, gostaríamos de decidir se sentenças quantificadas são verdadeiras ou falsas. Considere a sentença

$$
\forall x \exists y (y \lt x)\text{.}
$$

Você leria isso como, “para todo \(x\) existe algum \(y\) tal que \(y\) é menor que \(x\text{.}\)” Isso é verdade? A resposta depende de qual é o nosso _domínio de discurso_: quando dizemos “para todo” \(x\text{,}\) queremos dizer todos os inteiros positivos ou todos os números reais ou todos os elementos de algum outro conjunto? Geralmente essa informação está implícita. Em matemática discreta, quase sempre quantificamos sobre os _números naturais_, 0, 1, 2, …, então vamos tomar isso como nosso domínio de discurso aqui.

Para que a sentença seja verdadeira, precisamos que, não importa qual número natural selecionemos, sempre haja algum número natural estritamente menor. Talvez pudéssemos deixar \(y\) ser \(x-1\text{?}\) Mas aqui está o problema: e se \(x = 0\text{?}\) Então \(y = -1\) e isso _não é um número!_ (no nosso domínio de discurso). Assim vemos que a sentença é falsa porque existe um número que é menor ou igual a todos os outros números. Em símbolos,

$$
\exists x \forall y (y \ge x)\text{.}
$$

Para mostrar que a sentença original é falsa, provamos que a _negação_ era verdadeira. Observe como a negação e a sentença original se comparam. Isso é típico.

#### Quantificadores e Negação.

> \(\neg \forall x P(x)\) é equivalente a \(\exists x \neg P(x)\text{.}\)
>
> \(\neg \exists x P(x)\) é equivalente a \(\forall x \neg P(x) \text{.}\)

Essencialmente, podemos passar o símbolo de negação por cima de um quantificador, mas isso faz com que o quantificador mude de tipo. Isso não deveria ser surpreendente: se nem tudo tem uma propriedade, então algo não tem essa propriedade. E se não existe algo com uma propriedade, então tudo não tem essa propriedade.

#### Quantificadores Implícitos.

É sempre uma boa ideia ser preciso em matemática. Às vezes, porém, podemos relaxar um pouco, desde que todos concordemos com uma convenção. Um exemplo de tal convenção é supor que sentenças contendo predicados com variáveis livres são pretendidas como sentenças, onde as variáveis são universalmente quantificadas.

Por exemplo, você acredita que, se uma forma é um quadrado, então ela é um retângulo? Mas como isso pode ser verdade se não é uma sentença? Para ser um pouco mais preciso, temos dois predicados: \(S(x)\) representando “\(x\) é um quadrado” e \(R(x)\) representando “\(x\) é um retângulo”. A _sentença_ que estamos olhando é,

$$
S(x) \imp R(x)\text{.}
$$

Isso não é nem verdadeiro nem falso, pois não é uma sentença. Mas, convenhamos! Todos sabemos que pretendíamos considerar a sentença,

$$
\forall x (S(x) \imp R(x))\text{,}
$$

e é isso que nossa convenção nos diz para considerar.

Da mesma forma, muitas vezes seremos um pouco descuidados quanto à distinção entre um predicado e uma sentença. Por exemplo, podemos escrever, _seja \(P(n)\) a _sentença_, “\(n\) é primo,”_ o que é tecnicamente incorreto. Está implícito que queremos dizer que estamos definindo \(P(n)\) como um predicado, que para cada \(n\) se torna a sentença, \(n\) é primo.
