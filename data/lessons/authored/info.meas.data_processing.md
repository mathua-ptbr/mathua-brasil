# Cadeias de Markov e a desigualdade de processamento de dados

Um processamento determinístico ou estocástico de dados não pode criar nova informação sobre uma fonte. A desigualdade de processamento de dados torna isso preciso para a divergência KL e a informação mútua sempre que as variáveis formam uma cadeia de Markov.

## Cadeias de Markov e a desigualdade de processamento de dados

Um triplo $X-Y-Z$ forma uma cadeia de Markov quando $I(X;Z\mid Y)=0$, equivalentemente $p(x,z\mid y)=p(x\mid y)p(z\mid y)$ sempre que $p(y)>0$. Para qualquer cadeia desse tipo, a desigualdade de processamento de dados afirma que
$$I(X;Z)\le I(X;Y)$$
e, mais geralmente, $I(X;Z)\le I(X^m;Y^n)$ sob processamento local. A demonstração usa a regra da cadeia: $I(X;Y,Z)=I(X;Y)+I(X;Z\mid Y)=I(X;Y)$ pela condição de Markov, e também $I(X;Y,Z)=I(X;Z)+I(X;Y\mid Z)\ge I(X;Z)$, porque a informação mútua condicional é não negativa.

## Contração da entropia relativa e da informação mútua

No nível das distribuições, o processamento por um canal $W(z\mid y)$ fornece leis de saída $p_Z$ e $q_Z$. A desigualdade de processamento de dados para a entropia relativa é
$$D(p_Z\Vert q_Z)\le D(p_Y\Vert q_Y).$$
Ela decorre ao escrever a divergência conjunta $D(p_{YZ}\Vert q_{YZ})$ pela regra da cadeia de duas maneiras e aplicar a não negatividade da divergência KL condicional. A informação mútua é a divergência entre uma lei conjunta e o produto das marginais, de modo que herda a contração sob qualquer canal de $Y$ para $Z$. A igualdade na contração da informação mútua ocorre quando o processamento preserva toda a informação sobre $X$, que é a condição de estatística suficiente $I(X;Y\mid Z)=0$.

## Canais em cascata e condições de igualdade

Para canais binários simétricos em série com probabilidades de cruzamento $e_1$ e $e_2$, a composição é novamente um canal binário simétrico com cruzamento efetivo
$$e_{\mathrm{eff}}=e_1+e_2-2e_1e_2.$$
Com entrada uniforme, a informação mútua após a cascata é $I(X;Z)=1-h_2(e_{\mathrm{eff}})$. Como $e_{\mathrm{eff}}\ge e_1$ para $e_2\in[0,1/2]$, a perda de divergência é visível. Para uma cadeia de Markov geral, a igualdade $I(X;Z)=I(X;Y)$ vale se e somente se $X-Y-Z$ é uma cadeia de Markov e $I(X;Y\mid Z)=0$, ou seja, $Z$ é uma estatística suficiente para $X$.

## Dedução

Para uma cadeia de Markov $X-Y-Z$, a informação mútua condicional $I(X;Z\mid Y)$ se anula. Expandindo $I(X;Y,Z)$ em duas ordens da regra da cadeia, obtém-se
$$I(X;Y)+I(X;Z\mid Y)=I(X;Z)+I(X;Y\mid Z).$$
Ambas as informações mútuas condicionais são não negativas, então descartá-las fornece $I(X;Z)\le I(X;Y)$. No nível das distribuições, a mesma expansão em duas ordens de $D(p_{YZ}\Vert q_{YZ})$ e a não negatividade da divergência condicional fornecem $D(p_Z\Vert q_Z)\le D(p_Y\Vert q_Y)$.

## Exemplo resolvido

Coloque em cascata dois canais binários simétricos, cada um com probabilidade de cruzamento $1/4$. O cruzamento efetivo é
$$e_{\mathrm{eff}}=\tfrac14+\tfrac14-2\cdot\tfrac14\cdot\tfrac14=\tfrac12-\tfrac18=\tfrac38.$$
A entrada é uniforme, então antes do segundo canal $I(X;Y)=1-h_2(1/4)=0,188722$ bits. Após ambos os canais, $I(X;Z)=1-h_2(3/8)=1-0,954434=0,045566$ bits. A desigualdade $0,045566\le 0,188722$ vale com uma perda estrita de 0,143156 bits. Uma verificação direta do cruzamento efetivo vem de enumerar se ocorre um número ímpar de flips entre os dois bits independentes.

## Contraexemplo

A desigualdade de processamento de dados exige a estrutura de Markov ou um canal de processamento. Seja $X$ um bit honesto, seja $Y$ um bit de ruído honesto independente e defina $Z=X\oplus Y$. Então $Y$ sozinho dá $I(X;Y)=0$, enquanto $Z$ determina $X$, de modo que $I(X;Z)=1$. O triplo $X,Y,Z$ não satisfaz $p(z\mid x,y)=p(z\mid y)$ na cadeia exigida $X-Y-Z$, portanto não há contradição.

### Erro comum

Um uso incorreto frequente é aplicar $I(X;Z)\le I(X;Y)$ quando $Z$ depende tanto de $X$ quanto de $Y$ de uma forma que viola $X-Y-Z$. Outro erro é escrever a desigualdade ao contrário, afirmando que o processamento aumenta a informação porque a saída parece mais limpa. O pós-processamento só pode descartar informação no sentido da informação mútua esperada.

## Conceitos relacionados

Esta aula se apoia na informação mútua condicional e nas cadeias de Markov e prepara a desigualdade de Fano, as recíprocas da codificação de canal e os limites de taxa-distorção.
