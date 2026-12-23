> Conteúdo adaptado de [Algebrica](https://algebrica.org/propositional-logic/), CC BY-NC 4.0

## Linguagem proposicional

1.A lógica proposicional estuda argumentos cuja validade depende de como os conectivos proposicionais combinam proposições. Ela trata cada proposição atômica como verdadeira ou falsa e determina o valor-verdade de uma proposição composta a partir dos valores-verdade de seus componentes.

2.O conteúdo de uma proposição atômica é irrelevante para esse cálculo. Se um argumento tem a forma $p,$ $p \rightarrow q,$ logo $q,$ sua validade depende dessa forma, independentemente das proposições representadas por $p$ e $q.$ Essa restrição torna a lógica proposicional precisa, mas também limita o que a linguagem pode expressar.

3.Uma linguagem proposicional $\mathrm{Prop}[P]$ tem símbolos atômicos, conectivos lógicos e parênteses. O conjunto $P$ contém os símbolos de proposições atômicas, por exemplo $P = \\{p, q, r\\}.$ Os parênteses registram como os conectivos agrupam as fórmulas.

4.A linguagem usada aqui tem os seguintes conectivos:

5.

  * Negação $\neg$
  * Conjunção $\wedge$
  * Disjunção $\lor$
  * Condicional material $\rightarrow$
  * Bicondicional material $\leftrightarrow$
  * Disjunção exclusiva $\oplus$


6.A escolha dos conectivos primitivos é convencional. O bicondicional e a disjunção exclusiva podem ser definidos a partir de outros conectivos, mas símbolos separados tornam as fórmulas usuais mais curtas.

7.A linguagem também tem duas constantes proposicionais, $\top$ e $\bot.$ A primeira é verdadeira sob toda interpretação, a segunda é falsa sob toda interpretação. Elas não recebem argumentos, portanto são conectivos de aridade zero, e cada uma delas tem o valor-verdade de uma fórmula composta, $\top$ o de $p \lor \neg p$ e $\bot$ o de $p \wedge \neg p.$

8.Uma fórmula construída a partir dos símbolos em $P$ de acordo com as regras de formação é uma fórmula bem formada (FBF). As proposições atômicas são as FBFs mais simples, enquanto toda outra FBF tem uma ou mais FBFs como componentes imediatos.

## Conectivos lógicos

9.Um conectivo é verofuncional quando os valores-verdade de seus componentes imediatos determinam de modo único o valor-verdade da fórmula composta. Todo conectivo em $\mathrm{Prop}[P]$ é verofuncional.

10.

  * A negação $\neg p$ é verdadeira exatamente quando $p$ é falsa.
  * A conjunção $p \wedge q$ é verdadeira exatamente quando $p$ e $q$ são ambas verdadeiras.
  * A disjunção $p \lor q$ é verdadeira exatamente quando ao menos uma de $p$ e $q$ é verdadeira. O conectivo $\lor$ tem o sentido inclusivo, então $p \lor q$ também é verdadeira quando ambos os disjuntos são verdadeiros.
  * O condicional material $p \rightarrow q$ é falso exatamente quando seu antecedente $p$ é verdadeiro e seu consequente $q$ é falso.
  * O bicondicional material $p \leftrightarrow q$ é verdadeiro exatamente quando $p$ e $q$ têm o mesmo valor-verdade.
  * A disjunção exclusiva $p \oplus q$ é verdadeira exatamente quando $p$ e $q$ têm valores-verdade diferentes.


11.A direção de um condicional exige cuidado. A proposição "$p$ somente se $q$" é $p \rightarrow q,$ enquanto "$p$ se $q$" é $q \rightarrow p.$ Na primeira fórmula, $p$ é condição suficiente para $q,$ e $q$ é condição necessária para $p.$

12.A linguagem comum tem conectivos que não são verofuncionais. A verdade de "é necessário que $p$" não é determinada pela verdade de $p$ sozinha. Palavras como "mas" e "embora" podem expressar um contraste que a conjunção não retém, enquanto um condicional contrafactual não é, em geral, verofuncional. Uma simbolização em lógica proposicional tem apenas a estrutura verofuncional da proposição original.

## Exemplo de simbolização

13.Considere uma linguagem proposicional $\mathrm{Prop}[P]$ sobre $P = \\{p, q\\},$ com a seguinte chave de simbolização:

14.

  * $p =$ a porta está aberta.
  * $q =$ a janela está aberta.


15.As duas proposições atômicas e os conectivos bastam para simbolizar várias proposições compostas.

16.

  * A porta não está aberta escreve-se $\neg p.$
  * A porta e a janela estão ambas abertas escreve-se $p \wedge q.$
  * A porta ou a janela está aberta, possivelmente ambas, escreve-se $p \lor q.$
  * Se a porta está aberta, então a janela está aberta escreve-se $p \rightarrow q.$
  * A porta está aberta se e somente se a janela está aberta escreve-se $p \leftrightarrow q.$
  * Ou a porta ou a janela está aberta, mas não ambas, escreve-se $p \oplus q.$
  * Nem a porta nem a janela está aberta escreve-se $\neg(p \lor q).$
  * A negação do condicional "se a porta está aberta, então a janela está aberta" escreve-se $\neg(p \rightarrow q).$


17.Os parênteses são necessários nas duas últimas fórmulas porque a negação tem a fórmula composta inteira como seu escopo. Assim, $\neg(p \lor q)$ difere de $\neg p \lor q.$

## Regras de formação

18.As regras de formação são uma definição indutiva das FBFs de $\mathrm{Prop}[P].$

19.

  * Toda proposição atômica $p \in P$ é uma FBF, e as constantes $\top$ e $\bot$ são FBFs.
  * Se $\varphi$ é uma FBF, então $\neg\varphi$ é uma FBF.
  * Se $\varphi$ e $\psi$ são FBFs, então cada uma de $(\varphi \wedge \psi),$ $(\varphi \lor \psi),$ $(\varphi \rightarrow \psi),$ $(\varphi \leftrightarrow \psi),$ e $(\varphi \oplus \psi)$ é uma FBF.
  * Nenhuma outra expressão é uma FBF.


20.A última cláusula exclui toda cadeia que não possa ser obtida por um número finito de aplicações das cláusulas anteriores. Essas cláusulas também determinam a estrutura de cada fórmula. Toda FBF composta tem um único conectivo principal, o conectivo aplicado no último passo de sua construção.

21.Omitimos o par mais externo de parênteses quando não resulta ambiguidade. Sob essa convenção, o conectivo principal de $\neg(p \wedge q)$ é $\neg,$ enquanto o conectivo principal de $\neg p \wedge q$ é $\wedge.$ O escopo de uma ocorrência de um conectivo é a subfórmula à qual essa ocorrência se aplica. Os parênteses, portanto, determinam tanto o conectivo principal quanto o escopo dos conectivos internos.

22.Duas convenções adicionais eliminam os parênteses restantes. Os conectivos têm uma ordem de precedência, do que liga mais fortemente ao que liga menos:

$$ \neg \quad \wedge \quad \lor \quad \rightarrow \quad \leftrightarrow $$

23.A fórmula $\neg p \wedge q \rightarrow r$ é, portanto, uma abreviação de $((\neg p) \wedge q) \rightarrow r.$ Conectivos de igual precedência associam-se à esquerda, então $p \wedge q \wedge r$ abrevia $(p \wedge q) \wedge r.$ O agrupamento é irrelevante para $\wedge$ e $\lor,$ que são associativos, e não é irrelevante para $\rightarrow.$ Sob $M(p) = M(q) = M(r) = F$ a fórmula $(p \rightarrow q) \rightarrow r$ é falsa enquanto $p \rightarrow (q \rightarrow r)$ é verdadeira.

> 24.
> 
> Vários textos leem uma cadeia de condicionais à direita, de modo que $p \rightarrow q \rightarrow r$ abrevia $p \rightarrow (q \rightarrow r).$ As duas convenções discordam, e parênteses explícitos em condicionais aninhados evitam a ambiguidade.

## Semântica

25.A semântica da lógica proposicional tem dois valores-verdade:

$$ \mathrm{Bool} := \\{\ T, F\ \\} $$

26.As constantes recebem o mesmo valor em todos os casos, $T$ para $\top$ e $F$ para $\bot.$ As tabelas-verdade características definem os conectivos. Uma única tabela para os seis conectivos é a seguinte:

$$ \begin{array}{cc|cccccc} p & q & \neg p & p \wedge q & p \lor q & p \rightarrow q & p \leftrightarrow q & p \oplus q \\\\[6pt] \hline T & T & F & T & T & T & T & F \\\\[6pt] T & F & F & F & T & F & F & T \\\\[6pt] F & T & T & F & T & T & F & T \\\\[6pt] F & F & T & F & F & T & T & F \end{array} $$

27.Uma tabela-verdade completa tem uma linha para cada atribuição de valores-verdade às proposições atômicas distintas de uma fórmula. Se uma fórmula contém $n$ proposições atômicas distintas, sua tabela-verdade completa tem $2^n$ linhas. A coluna sob o conectivo principal contém o valor-verdade da fórmula inteira em cada atribuição.

28.A tabela também fornece as seguintes equivalências lógicas:

29.

  * $p \rightarrow q \equiv \neg p \lor q$
  * $p \leftrightarrow q \equiv (p \rightarrow q) \wedge (q \rightarrow p)$
  * $p \oplus q \equiv (p \lor q) \wedge \neg(p \wedge q)$


30.O símbolo $\equiv$ é uma relação da metalinguagem entre fórmulas. Ele significa que as fórmulas têm o mesmo valor-verdade sob toda atribuição. O símbolo não é outro conectivo de $\mathrm{Prop}[P].$

## Interpretações

31.Uma interpretação, também chamada de valoração em lógica proposicional, é uma função que atribui um valor-verdade a cada proposição atômica em $P$:

$$ M : P \rightarrow \\{T, F\\} $$

32.O valor de uma fórmula composta sob $M$ é então determinado recursivamente por sua formação e pelas tabelas-verdade dos conectivos.

33.

  * Se $\varphi$ é verdadeira sob $M,$ escrevemos $M \models \varphi$ e chamamos $M$ de modelo de $\varphi.$
  * Se $\varphi$ é falsa sob $M,$ escrevemos $M \not\models \varphi$ e chamamos $M$ de contramodelo de $\varphi.$


34.Considere a interpretação em que $p$ é verdadeira e $q$ é falsa. A fórmula $p \rightarrow \neg q$ tem a seguinte linha:

$$ \begin{array}{cc|cc} p & q & \neg q & p \rightarrow \neg q \\\\[6pt] \hline T & F & T & T \end{array} $$

35.Sob essa interpretação, o antecedente $p$ e o consequente $\neg q$ são verdadeiros. Logo $p \rightarrow \neg q$ é verdadeira, e $M \models p \rightarrow \neg q.$

36.As noções a seguir são definidas quantificando sobre interpretações.

37.

  * Uma fórmula $\varphi$ é satisfatível se alguma interpretação a satisfaz.
  * Uma fórmula $\varphi$ é uma tautologia se toda interpretação a satisfaz.
  * Uma fórmula $\varphi$ é uma contradição se nenhuma interpretação a satisfaz.
  * Uma fórmula $\varphi$ é contingente se alguma interpretação a satisfaz e alguma interpretação não a satisfaz.


38.Assim, toda tautologia e toda fórmula contingente é satisfatível, enquanto toda contradição é insatisfatível. Um conjunto de fórmulas $S$ é conjuntamente satisfatível se alguma interpretação satisfaz toda fórmula em $S.$ Se tal interpretação não existe, $S$ é conjuntamente insatisfatível, ou inconsistente.

39.Duas fórmulas $\varphi$ e $\psi$ são logicamente equivalentes quando concordam sob toda interpretação:

$$ \varphi \equiv \psi \Longleftrightarrow \forall M \ (M \models \varphi \Longleftrightarrow M \models \psi) $$

## Consequência lógica

40.Uma fórmula $\varphi$ é consequência lógica de um conjunto de fórmulas $S$ se toda interpretação que satisfaz todas as fórmulas em $S$ também satisfaz $\varphi.$ Essa relação escreve-se da seguinte forma:

$$ S \models \varphi $$

41.De modo equivalente, nenhuma interpretação torna todas as fórmulas em $S$ verdadeiras e $\varphi$ falsa. O símbolo $\models$ é uma relação na metalinguagem, enquanto $\rightarrow$ é um conectivo que forma uma nova fórmula. Para duas fórmulas $\varphi$ e $\psi,$ a conexão entre elas é a seguinte:

$$ \varphi \models \psi \Longleftrightarrow \models \varphi \rightarrow \psi $$

42.Considere o conjunto $S = \\{p, p \rightarrow q\\}$ e a consequência proposta $q.$ A tabela-verdade relevante é a seguinte:

$$ \begin{array}{cc|c} p & q & p \rightarrow q \\\\[6pt] \hline T & T & T \\\\[6pt] T & F & F \\\\[6pt] F & T & T \\\\[6pt] F & F & T \end{array} $$

43.Somente a primeira linha torna ambos os membros de $S$ verdadeiros, e essa linha também torna $q$ verdadeira. Portanto $S \models q.$ A regra de inferência correspondente é o modus ponens.

44.Uma terceira formulação da relação substitui a inspeção dos modelos de $S$ por uma pergunta sobre um único conjunto de fórmulas:

$$ S \models \varphi \Longleftrightarrow S \cup \\{\neg\varphi\\} \ \text{é insatisfatível} $$

45.Suponha $S \models \varphi$ e seja $M$ satisfazendo toda fórmula de $S \cup \\{\neg\varphi\\}.$ De $M \models S$ obtemos $M \models \varphi,$ enquanto $M \models \neg\varphi$ dá $M \not\models \varphi,$ e as duas conclusões são incompatíveis. Reciprocamente, suponha que $S \cup \\{\neg\varphi\\}$ é insatisfatível e seja $M \models S.$ Se $\varphi$ fosse falsa sob $M,$ então $M$ satisfaria $\neg\varphi$ e, portanto, todo o conjunto. Logo todo modelo de $S$ é modelo de $\varphi.$ Os [procedimentos de dedução automatizada](<../automated-deduction-in-propositional-logic/>) testam o lado direito, já que uma prova de insatisfatibilidade pode ser buscada mecanicamente.

## Regras de inferência

46.Uma regra de inferência é um padrão esquemático para derivar uma conclusão de uma ou mais premissas. Se $S \vdash \varphi,$ então $\varphi$ tem uma derivação a partir de premissas em $S$ dentro do sistema de prova escolhido. O símbolo $\vdash$ diz respeito a derivações, enquanto $\models$ diz respeito a interpretações.

47.Um sistema de prova é correto quando $S \vdash \varphi$ implica $S \models \varphi,$ e é completo quando $S \models \varphi$ implica $S \vdash \varphi.$ Os sistemas de prova usuais para a lógica proposicional têm ambas as propriedades. O fecho dedutivo de $S$ é o conjunto de suas consequências lógicas:

$$ \mathrm{Cn}(S) := \\{\ \varphi \mid S \models \varphi \ \\} $$

48.Para um sistema correto e completo, $\mathrm{Cn}(S)$ é também o conjunto das fórmulas deriváveis de $S.$ Ele é infinito para todo $S,$ pois contém toda tautologia da linguagem.

49.O modus ponens deriva $q$ de $p$ e $p \rightarrow q$:

$$ \frac{p \qquad p \rightarrow q}{q} $$

50.O modus tollens deriva $\neg p$ de $\neg q$ e $p \rightarrow q$:

$$ \frac{\neg q \qquad p \rightarrow q}{\neg p} $$

51.O silogismo hipotético deriva $p \rightarrow r$ de $p \rightarrow q$ e $q \rightarrow r$:

$$ \frac{p \rightarrow q \qquad q \rightarrow r}{p \rightarrow r} $$

52.Em cada esquema, as fórmulas acima da linha são as premissas e a fórmula abaixo da linha é a conclusão.

53.Por exemplo, seja $p$ significando que está chovendo, seja $q$ significando que o chão está molhado, e seja $r$ significando que a partida foi cancelada. De $p \rightarrow q$ e $q \rightarrow r,$ o silogismo hipotético dá $p \rightarrow r.$ Se $p$ também é uma premissa, o modus ponens dá $r.$

54.Outras regras governam os conectivos restantes. A eliminação da conjunção e a introdução da conjunção relacionam uma conjunção a seus conjuntos, a introdução da disjunção enfraquece uma fórmula para uma disjunção, e o silogismo disjuntivo remove um disjunto:

$$ \frac{\varphi \wedge \psi}{\varphi} \qquad \frac{\varphi \qquad \psi}{\varphi \wedge \psi} \qquad \frac{\varphi}{\varphi \lor \psi} \qquad \frac{\varphi \lor \psi \qquad \neg\varphi}{\psi} $$

55.Uma única regra, a [resolução](<../automated-deduction-in-propositional-logic/>), cobre o modus ponens, o modus tollens e o silogismo disjuntivo de uma só vez, e é a regra sobre a qual se constrói a busca mecânica de provas.

## Formas normais

56.Um literal é uma proposição atômica ou a negação de uma proposição atômica. Uma cláusula é uma disjunção de literais, e um termo é uma conjunção de literais.

57.Uma fórmula está na forma normal conjuntiva (FNC) se é uma conjunção de cláusulas:

$$ (l_{1,1} \lor \cdots \lor l_{1,k}) \wedge (l_{2,1} \lor \cdots \lor l_{2,m}) \wedge \cdots $$

58.Uma fórmula está na forma normal disjuntiva (FND) se é uma disjunção de termos:

$$ (l_{1,1} \wedge \cdots \wedge l_{1,k}) \lor (l_{2,1} \wedge \cdots \wedge l_{2,m}) \lor \cdots $$

59.Em qualquer das formas normais, ocorrem apenas $\neg,$ $\wedge,$ e $\lor,$ e toda negação tem uma proposição atômica como seu escopo. Um único literal é tanto uma cláusula quanto um termo, então é tanto uma fórmula na FNC quanto uma fórmula na FND.

60.Toda fórmula proposicional é logicamente equivalente a uma fórmula na FNC e a uma fórmula na FND. Um método de conversão primeiro remove $\rightarrow,$ $\leftrightarrow,$ e $\oplus,$ depois move cada negação para dentro por dupla negação e pelas leis de De Morgan, e por fim aplica as leis distributivas.

61.Por exemplo, considere $\neg(p \lor q) \rightarrow r.$ A equivalência $\varphi \rightarrow \psi \equiv \neg\varphi \lor \psi$ dá o seguinte cálculo:

$$ \neg(p \lor q) \rightarrow r \equiv \neg\neg(p \lor q) \lor r \equiv (p \lor q) \lor r $$

62.A fórmula resultante é equivalente a $p \lor q \lor r.$ Ela é uma única cláusula e, portanto, está na FNC. Como cada disjunto é também um termo de um literal, a mesma fórmula está na FND.

63.Uma tabela-verdade completa fornece outra prova dos teoremas das formas normais. Para a FND, tome cada linha em que a fórmula original é verdadeira, forme um termo que é verdadeiro somente nessa linha, e faça a disjunção desses termos. Para a FNC, tome cada linha em que a fórmula é falsa, forme uma cláusula que é falsa somente nessa linha, e faça a conjunção dessas cláusulas. Quando a fórmula é uma contradição, $p \wedge \neg p$ é uma forma normal equivalente. Quando é uma tautologia, $p \lor \neg p$ é uma forma normal equivalente.

64.O procedimento DPLL e vários métodos de satisfatibilidade relacionados tomam fórmulas na FNC como entrada, assim como o [procedimento de resolução](<../automated-deduction-in-propositional-logic/>).

O Grafo

Conceito

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Intermediário

2

Requer

2

Habilita

Os seguintes conceitos, [Funções](https://algebrica.org/functions/), [Conjuntos](https://algebrica.org/sets/), são exigidos como pré-requisitos para este verbete.
