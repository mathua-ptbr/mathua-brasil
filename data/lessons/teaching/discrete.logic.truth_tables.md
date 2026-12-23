> Conteúdo extraído de [Discrete Mathematics: An Open Introduction, 3rd ed](https://discrete.openmathbooks.org/dmoi3/sec_propositional.html) por Oscar Levin, CC BY-SA 4.0

# Tabelas-verdade

##  Seção 3.1 Lógica Proposicional

######  Investigue!

Você encontra dois trolls jogando Stratego®. Eles lhe dizem:

> Troll 1: Se somos primos, então ambos somos trapaceiros.
>
> Troll 2: Somos primos ou ambos somos trapaceiros.

Será que os dois trolls podem ser cavaleiros? Lembre-se de que todos os trolls são ou cavaleiros que sempre dizem a verdade, ou trapaceiros que sempre mentem.

Uma proposição é simplesmente uma afirmação. A lógica proposicional estuda as maneiras pelas quais as afirmações podem se relacionar entre si. É importante lembrar que a lógica proposicional não se importa realmente com o conteúdo das afirmações. Por exemplo, em termos de lógica proposicional, as afirmações "se a lua é feita de queijo, então as bolas de basquete são redondas" e "se as aranhas têm oito patas, então Sam anda mancando" são exatamente a mesma coisa. Ambas são implicações: afirmações da forma \(P \imp Q\text{.}\)

###  Subseção Tabelas-verdade

Eis uma pergunta sobre jogar Banco Imobiliário:

> Se você tirar mais duplas do que qualquer outro jogador, então você vai perder, ou se você perder, então você deve ter comprado o maior número de propriedades.

Verdadeiro ou falso? Vamos responder a essa pergunta sem precisar saber nada sobre Banco Imobiliário. Em vez disso, vamos olhar para a _forma_ lógica da afirmação.

Precisamos decidir quando a afirmação \((P \imp Q) \vee (Q \imp R)\) é verdadeira. Usando as definições dos conectivos da Seção 0.2, vemos que, para que isso seja verdadeiro, ou \(P \imp Q\) deve ser verdadeira, ou \(Q \imp R\) deve ser verdadeira (ou ambas). Essas são verdadeiras se ou \(P\) é falsa ou \(Q\) é verdadeira (no primeiro caso) e \(Q\) é falsa ou \(R\) é verdadeira (no segundo caso). Então — pois é, fica meio confuso. Felizmente, podemos montar uma tabela para acompanhar todas as possibilidades. Entram em cena as tabelas-verdade. A ideia é esta: em cada linha, listamos uma combinação possível de V's e F's (para verdadeiro e falso) para cada uma das variáveis sentenciais, e então marcamos se a afirmação em questão é verdadeira ou falsa naquele caso. Fazemos isso para toda combinação possível de V's e F's. Assim, podemos ver claramente em quais casos a afirmação é verdadeira ou falsa. Para afirmações complicadas, primeiro preenchemos os valores de cada parte da afirmação, como forma de dividir nossa tarefa em partes menores e mais fáceis de gerenciar.

Como o valor-verdade de uma afirmação é completamente determinado pelos valores-verdade de suas partes e por como elas estão conectadas, tudo o que você realmente precisa saber são as tabelas-verdade de cada um dos conectivos lógicos. Aqui estão elas:

\(P\) | \(Q\) | \(P\wedge Q\)
---|---|---
V | V | V
V | F | F
F | V | F
F | F | F

\(P\) | \(Q\) | \(P\vee Q\)
---|---|---
V | V | V
V | F | V
F | V | V
F | F | F

\(P\) | \(Q\) | \(P\imp Q\)
---|---|---
V | V | V
V | F | F
F | V | V
F | F | V

\(P\) | \(Q\) | \(P\iff Q\)
---|---|---
V | V | V
V | F | F
F | V | F
F | F | V

A tabela-verdade da negação é assim:

\(P\) | \(\neg P\)
---|---
V | F
F | V

Nenhuma dessas tabelas-verdade deve ser surpresa; todas elas apenas reafirmam as definições dos conectivos. Vamos tentar outra.

####  Exemplo 3.1.1.

Monte uma tabela-verdade para a afirmação \(\neg P \vee Q\text{.}\)

Agora vamos responder à nossa pergunta sobre o Banco Imobiliário:

####  Exemplo 3.1.2.

Analise a afirmação "se você tirar mais duplas do que qualquer outro jogador, você vai perder, ou que se você perder, você deve ter comprado o maior número de propriedades", usando tabelas-verdade.

A afirmação sobre o Banco Imobiliário é um exemplo de tautologia, uma afirmação que é verdadeira apenas com base em sua forma lógica. Tautologias são sempre verdadeiras, mas não nos dizem muito sobre o mundo. Nenhum conhecimento sobre o Banco Imobiliário foi necessário para determinar que a afirmação era verdadeira. De fato, é igualmente verdadeiro que "Se a lua é feita de queijo, então Elvis ainda está vivo, ou se Elvis ainda está vivo, então os unicórnios têm 5 patas."

###  Subseção Equivalência Lógica

Você deve ter notado no Exemplo 3.1.1 que a coluna final da tabela-verdade de \(\neg P \vee Q\) é idêntica à coluna final da tabela-verdade de \(P \imp Q\text{:}\)

\(P\) | \(Q\) | \(P \imp Q\) | \(\neg P \vee Q\)
---|---|---|---
V | V | V | V
V | F | F | F
F | V | V | V
F | F | V | V

Isso diz que, não importa o que \(P\) e \(Q\) sejam, as afirmações \(\neg P \vee Q\) e \(P \imp Q\) são ambas verdadeiras ou ambas falsas. Dizemos, portanto, que essas afirmações são logicamente equivalentes.

#### Equivalência Lógica.

Duas afirmações (moleculares) \(P\) e \(Q\) são logicamente equivalentes desde que \(P\) seja verdadeira exatamente quando \(Q\) é verdadeira. Ou seja, \(P\) e \(Q\) têm o mesmo valor-verdade sob qualquer atribuição de valores-verdade às suas partes atômicas.

Para verificar que duas afirmações são logicamente equivalentes, você pode montar uma tabela-verdade para cada uma e verificar se as colunas das duas afirmações são idênticas.

Reconhecer duas afirmações como logicamente equivalentes pode ser muito útil. Reformular uma afirmação matemática frequentemente pode trazer compreensão sobre o que ela está dizendo, ou sobre como prová-la ou refutá-la. Usando tabelas-verdade, podemos verificar sistematicamente que duas afirmações são de fato logicamente equivalentes.

####  Exemplo 3.1.3.

As afirmações "não vai chover nem nevar" e "não vai chover e não vai nevar" são logicamente equivalentes?

Observe que este exemplo nos dá uma maneira de "distribuir" uma negação sobre uma disjunção (um "ou"). Temos uma regra semelhante para distribuir sobre conjunções ("e"s):

#### Leis de De Morgan.

$$
\neg(P \wedge Q) \text{ é logicamente equivalente a } \neg P \vee \neg Q\text{.}
$$ $$
\neg(P \vee Q) \text{ é logicamente equivalente a } \neg P \wedge \neg Q\text{.}
$$

Isso sugere que pode haver uma espécie de "álgebra" que você poderia aplicar às afirmações (tudo bem, existe: chama-se _álgebra booleana_) para transformar uma afirmação em outra. Podemos começar a colecionar exemplos úteis de equivalência lógica e aplicá-los em sequência a uma afirmação, em vez de escrever uma tabela-verdade complicada.

As leis de De Morgan não ajudam diretamente com implicações, mas, como vimos acima, toda implicação pode ser escrita como uma disjunção:

#### Implicações são Disjunções.

$$
P \imp Q \text{ é logicamente equivalente a } \neg P \vee Q\text{.}
$$

Exemplo: "Se um número é múltiplo de 4, então ele é par" é equivalente a "um número não é múltiplo de 4 ou (então) ele é par."

Com isso e as leis de De Morgan, você pode pegar qualquer afirmação e _simplificá-la_ até o ponto em que as negações sejam aplicadas apenas a proposições atômicas. Bem, na verdade não, porque você poderia obter múltiplas negações empilhadas. Mas isso pode ser facilmente resolvido:

#### Dupla Negação.

$$
\neg \neg P \text{ é logicamente equivalente a } P\text{.}
$$

Exemplo: "Não é o caso que \(c\) não é ímpar" significa "\(c\) é ímpar."

Vamos ver como podemos aplicar as equivalências que encontramos até agora.

####  Exemplo 3.1.4.

Prove que as afirmações \(\neg(P \imp Q)\) e \(P\wedge \neg Q\) são logicamente equivalentes sem usar tabelas-verdade.

Observe que o exemplo acima ilustra que a negação de uma implicação NÃO é uma implicação: é uma conjunção! Vimos isso antes, na Seção 0.2, mas é tão importante e útil que merece uma segunda caixa azul aqui:

#### Negação de uma Implicação.

A negação de uma implicação é uma conjunção:

$$
\neg(P \imp Q) \text{ é logicamente equivalente a } P \wedge \neg Q\text{.}
$$

Ou seja, a única maneira de uma implicação ser falsa é que a hipótese seja verdadeira _E_ a conclusão seja falsa.

Para verificar que duas afirmações são logicamente equivalentes, você pode usar tabelas-verdade ou uma sequência de substituições logicamente equivalentes. O método da tabela-verdade, embora trabalhoso, tem a vantagem de poder verificar que duas afirmações NÃO são logicamente equivalentes.

####  Exemplo 3.1.5.

As afirmações \((P \vee Q) \imp R\) e \((P \imp R) \vee (Q \imp R)\) são logicamente equivalentes?

###  Subseção Deduções

######  Investigue!

Holmes possui dois ternos: um preto e um de tweed. Ele sempre usa ou um terno de tweed ou sandálias. Sempre que usa seu terno de tweed e uma camisa roxa, ele escolhe não usar gravata. Ele nunca usa o terno de tweed a menos que também esteja usando ou uma camisa roxa ou sandálias. Sempre que usa sandálias, também usa uma camisa roxa. Ontem, Holmes usou uma gravata borboleta. O que mais ele usou?

Anteriormente, afirmamos que o seguinte era um argumento válido:

> Se Edith comer seus legumes, então ela pode ganhar um biscoito. Edith comeu seus legumes. Portanto, Edith ganha um biscoito.

Como sabemos que isso é válido? Vamos olhar para a forma das afirmações. Seja \(P\) a afirmação "Edith come seus legumes" e \(Q\) a afirmação "Edith pode ganhar um biscoito." A forma lógica do argumento é então:

| \(P \imp Q\)
---|---
| \(P\)
\(\therefore\) | \(Q\)

Este é um exemplo de regra de dedução, uma forma de argumento que é sempre válida. Esta é uma regra particularmente famosa chamada _modus ponens_. Você está convencido de que é uma regra de dedução válida? Se não, considere a seguinte tabela-verdade:

\(P\) | \(Q\) | \(P\imp Q\)
---|---|---
V | V | V
V | F | F
F | V | V
F | F | V

Esta é apenas a tabela-verdade de \(P \imp Q\text{,}\) mas o que importa aqui é que todas as linhas da regra de dedução têm sua própria coluna na tabela-verdade. Lembre-se de que um argumento é válido desde que a conclusão deva ser verdadeira, dado que as premissas são verdadeiras. As premissas neste caso são \(P \imp Q\) e \(P\text{.}\) Quais _linhas_ da tabela-verdade correspondem a ambas sendo verdadeiras? \(P\) é verdadeira nas duas primeiras linhas e, dessas, apenas a primeira linha tem \(P \imp Q\) também verdadeira. E, vejam só, neste único caso, \(Q\) também é verdadeira. Então, se \(P\imp Q\) e \(P\) são ambas verdadeiras, vemos que \(Q\) também deve ser verdadeira.

Aqui estão mais alguns exemplos.

####  Exemplo 3.1.6.

Mostre que

| \(P \imp Q\)
---|---
| \(\neg P \imp Q\)
\(\therefore\) | \(Q\)

é uma regra de dedução válida.

####  Exemplo 3.1.7.

Decida se

| \(P \imp R\)
---|---
| \(Q \imp R\)
| \(R\)
\(\therefore\) | \(P \vee Q\)

é uma regra de dedução válida.

###  Subseção Além das Proposições

Como vimos na Seção 0.2, nem toda afirmação pode ser analisada usando apenas conectivos lógicos. Por exemplo, podemos querer trabalhar com a afirmação:

> Todos os primos maiores que 2 são ímpares.

Para escrever essa afirmação simbolicamente, devemos usar quantificadores. Podemos traduzir da seguinte forma:

$$
\forall x ((P(x) \wedge x \gt 2) \imp O(x))\text{.}
$$

Neste caso, estamos usando \(P(x)\) para denotar "\(x\) é primo" e \(O(x)\) para denotar "\(x\) é ímpar." Estas não são proposições, pois seu valor-verdade depende da entrada \(x\text{.}\) É melhor pensar em \(P\) e \(O\) como denotando _propriedades_ de sua entrada. O termo técnico para elas é predicados e, quando as estudamos em lógica, precisamos usar a lógica de predicados.

É importante enfatizar que a lógica de predicados _estende_ a lógica proposicional (de modo semelhante à maneira como a mecânica quântica estende a mecânica clássica). Você notará que nossa afirmação acima ainda usava os conectivos lógicos (proposicionais). Tudo o que aprendemos sobre equivalência lógica e deduções ainda se aplica. No entanto, a lógica de predicados nos permite analisar afirmações em uma resolução maior, aprofundando-nos nas proposições individuais \(P\text{,}\) \(Q\text{,}\) etc.

Um tratamento completo da lógica de predicados está além do escopo deste texto. Uma razão é que não existe um procedimento sistemático para decidir se duas afirmações na lógica de predicados são logicamente equivalentes (ou seja, não há análogo às tabelas-verdade aqui). Em vez disso, terminamos com dois exemplos de equivalência lógica e dedução, para despertar seu interesse.

####  Exemplo 3.1.8.

Suponha que afirmemos que não existe o menor número. Podemos traduzir isso para símbolos como

$$
\neg \exists x \forall y (x \le y)
$$

(literalmente, "não é verdade que existe um número \(x\) tal que, para todos os números \(y\text{,}\) \(x\) é menor ou igual a \(y\)").

No entanto, sabemos como a negação interage com os quantificadores: podemos passar uma negação por um quantificador trocando o tipo do quantificador (entre universal e existencial). Então a afirmação acima deve ser _logicamente equivalente_ a

$$
\forall x \exists y (y \lt x)\text{.}
$$

Observe que \(y \lt x\) é a negação de \(x \le y\text{.}\) Isso diz literalmente: "para todo número \(x\) existe um número \(y\) que é menor que \(x\text{.}\)" Vemos que esta é outra maneira de fazer nossa afirmação original.

####  Exemplo 3.1.9.

Você pode trocar a ordem dos quantificadores? Por exemplo, considere as duas afirmações:

$$
\forall x \exists y P(x,y) \qquad \mathrm{ e } \qquad \exists y \forall x P(x,y)\text{.}
$$

Elas são logicamente equivalentes?
