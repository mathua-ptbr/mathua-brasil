# Eliminação do corte

A eliminação do corte é o teorema estrutural central do cálculo de sequentes: qualquer derivação que use a regra de corte pode ser transformada em uma derivação sem corte do mesmo sequente. Um corte codifica o uso de um lema previamente demonstrado, de modo que eliminá-lo mostra que todo sequente válido tem uma prova cujas fórmulas são todas subfórmulas da conclusão. O teorema é o motor por trás das provas de consistência, da interpolação, do teorema da midsequente e da decidibilidade de muitas teorias proposicionais e de fragmentos de teorias de primeira ordem.

## A regra de corte e suas consequências diretas

No cálculo de sequentes clássico, a regra de corte tem a forma
$$\frac{\Gamma \vdash \Delta, A \qquad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}\;(\mathrm{Cut}),$$
onde $A$ é a **fórmula de corte**. No cálculo de sequentes intuicionista, o lado direito tem no máximo uma fórmula, e o corte é escrito com $\Delta$ vazio ou uma única fórmula. Uma prova é **sem corte** quando nenhum corte ocorre. Como os axiomas de identidade são atômicos, uma prova sem corte tem a **propriedade da subfórmula**: toda fórmula que aparece na prova é subfórmula de alguma fórmula do sequente final.

Dois corolários imediatos tornam visível a força do teorema. Primeiro, segue a **consistência** da lógica de primeira ordem clássica e intuicionista: o sequente vazio $\vdash\ $ não pode ser a conclusão de uma derivação sem corte, porque nenhuma regra de introdução tem $\vdash\ $ como conclusão e os axiomas atômicos têm uma fórmula em pelo menos um dos lados. Segundo, se $\Gamma \vdash \Delta, A$ e $A, \Pi \vdash \Sigma$ são deriváveis, então $\Gamma, \Pi \vdash \Delta, \Sigma$ também é derivável sem corte, pois o teorema se aplica à derivação com um corte.

## Posto de corte, altura da prova e medidas de terminação

Para provar a eliminação, mede-se o **posto** $|A|$ de uma fórmula pelo número de símbolos lógicos (conectivos e quantificadores) que ela contém, com $|A| = 0$ para fórmulas atômicas. Para uma derivação $\mathcal{D}$, define-se seu **posto de corte** $r(\mathcal{D})$ como o máximo $|A|$ sobre todas as fórmulas de corte que ocorrem em $\mathcal{D}$, tomando $r = 0$ se não houver cortes, e define-se sua **altura de corte** $h(\mathcal{D})$ como o número máximo de inferências de corte em um ramo. Um passo de redução ou diminui o posto de um corte mais acima, decompondo fórmulas principais, ou mantém o posto e diminui uma medida de altura.

O argumento de terminação é por indução sobre o par $(r, \nu)$, onde $\nu$ é o multiconjunto de alturas ou o tamanho da derivação acima do corte mais alto. No caso principal $A = B \land C$, uma subderivação à esquerda terminando com $(\land R)$ sobre $B, C$ e uma subderivação à direita começando com $(\land L)$ sobre $B \land C$ são substituídas por dois cortes sobre as fórmulas estritamente menores $B$ e $C$, de modo que o posto diminui. Os casos para $\lor, \to, \neg, \forall, \exists$ seguem o mesmo padrão, com substituição nos casos dos quantificadores. As conversões de comutação movem um corte acima de uma inferência que não é principal para a fórmula de corte; estas mantêm o posto, mas aproximam o corte dos axiomas até que ou o posto caia, ou um axioma encontre o corte e o corte desapareça.

## Conteúdo construtivo e cotas

Para a lógica proposicional, a redução pode ser organizada de modo que uma prova com $n$ cortes e sequente final de tamanho $s$ produza uma prova sem corte cujo tamanho é limitado por uma torre de exponenciais em $n$; em geral, a complexidade da eliminação do corte não é primitiva recursiva quando há quantificadores. O **teorema da midsequente** para uma derivação de primeira ordem com sequente final prenex produz uma derivação sem corte na qual todas as inferências de quantificadores ocorrem abaixo de uma derivação proposicional de uma midsequente. Cada passo de eliminação do corte substitui uma aplicação de lema copiando sua prova em todos os lugares onde a fórmula de corte foi usada; se uma fórmula de corte ocorre $k$ vezes na subderivação à direita e sua prova tem tamanho $s$, esse passo produz aproximadamente $k \cdot s$ sequentes antes de quaisquer reduções adicionais.

## Definição

Seja $\mathcal{L}$ uma linguagem de primeira ordem e considere um cálculo de sequentes para $\mathcal{L}$. Para uma fórmula $A$, define-se seu **tamanho lógico** $|A|$ recursivamente por $|A| = 0$ para $A$ atômica, $|\neg A| = |A| + 1$, $|A \circ B| = |A| + |B| + 1$ para $\circ \in \{\land, \lor, \to\}$ e $|Qx\,A| = |A| + 1$ para $Q \in \{\forall, \exists\}$. Uma derivação é **sem corte** se não contém nenhuma instância de $(\mathrm{Cut})$. Um corte é **principal** em uma inferência se a fórmula de corte é a fórmula principal dessa inferência em ambas as subderivações; um corte é **permutável** se não é principal na última inferência de pelo menos uma das subderivações.

## Teorema

**Teorema da eliminação do corte de Gentzen.** Todo sequente derivável no cálculo de sequentes de primeira ordem clássico ou intuicionista tem uma derivação sem corte. Mais precisamente, dada uma derivação $\mathcal{D}$ de $\Gamma \vdash \Delta$ com posto de corte $r$ e uma medida finita de altura de corte, existe uma sequência terminante de reduções que produz uma derivação sem corte de $\Gamma \vdash \Delta$. Em particular, um sequente derivável tem uma derivação na qual toda fórmula é subfórmula de uma fórmula em $\Gamma \cup \Delta$.

## Prova

Procede-se por indução sobre o posto de corte $r$, com uma indução interna sobre a altura das subderivações acima de um corte mais acima. Seja o último corte em uma derivação escolhida
$$\frac{\mathcal{D}_1}{\Gamma \vdash \Delta, A} \qquad \frac{\mathcal{D}_2}{A, \Pi \vdash \Sigma} \quad\Longrightarrow\quad \Gamma, \Pi \vdash \Delta, \Sigma.$$
Se a última inferência de $\mathcal{D}_1$ não é uma introdução à direita de $A$, ou a última inferência de $\mathcal{D}_2$ não é uma introdução à esquerda de $A$, empurra-se o corte para cima, ultrapassando essa inferência por meio de uma conversão de comutação; isso preserva $r$ e diminui estritamente a soma das alturas das duas subderivações acima do corte, de modo que a indução interna se aplica. Caso contrário, ambas as inferências são principais para $A$. Por exemplo, se $A = B \lor C$, então $\mathcal{D}_1$ termina com $(\lor R_1)$ ou $(\lor R_2)$ e $\mathcal{D}_2$ termina com $(\lor L)$ a partir de derivações de $B, \Pi \vdash \Sigma$ e $C, \Pi \vdash \Sigma$; substitui-se o corte por um corte sobre $B$ ou $C$ de posto estritamente menor que $r$, usando a indução interna sobre as subderivações originais para mover o corte para cima e a indução externa para eliminar os cortes de posto menor. O caso da implicação com $A = B \to C$ combina $(\to R)$ e $(\to L)$: primeiro corta-se a prova de $B$ na subderivação de $B$ na premissa esquerda de $(\to L)$, depois corta-se a prova resultante de $C$ com a prova de $C$ proveniente de $(\to L)$, ambas de posto menor. Os casos dos quantificadores substituem o termo fornecido por $(\forall L)$ ou $(\exists R)$ na derivação da variável própria e renomeiam a variável própria para evitar captura, diminuindo o posto em uma unidade. Todas as reduções terminam, de modo que a indução produz uma derivação sem corte.

## Exemplo resolvido

Suponha que uma prova de $\Gamma \vdash \Delta, B \land C$ termine com $(\land R)$ a partir de provas de $\Gamma \vdash \Delta, B$ e $\Gamma \vdash \Delta, C$, e que esse sequente seja usado por um corte com uma prova de $B \land C, \Pi \vdash \Sigma$ cujo último passo é $(\land L)$ a partir de $B, C, \Pi \vdash \Sigma$. O posto de $B \land C$ é $|B| + |C| + 1$. Substituir o corte produz dois cortes menores: primeiro corta-se $\Gamma \vdash \Delta, B$ com $B, C, \Pi \vdash \Sigma$ para obter $\Gamma, C, \Pi \vdash \Delta, \Sigma$, depois corta-se este com $\Gamma \vdash \Delta, C$ para obter $\Gamma, \Pi \vdash \Delta, \Sigma$. Ambas as novas fórmulas de corte têm tamanho $|B|$ ou $|C|$, estritamente abaixo de $|B| + |C| + 1$. Se uma árvore de prova contém $n$ nós de corte binários e, após a eliminação, cada corte duplica uma subárvore de $k$ sequentes uma vez, uma contagem inicial de $n \cdot k$ sequentes duplicados é reduzida passo a passo até que a árvore fique sem corte; para uma árvore binária completa concreta com 12 folhas, o número de nós internos é $12 - 1 = 11$ e o número total de nós é $12 + 11 = 23$.

## Contraexemplo

A eliminação do corte não preserva a forma exata de uma derivação: uma prova sem corte do mesmo sequente pode ser muito maior que uma prova com lemas. Por exemplo, o sequente $\vdash (P \lor Q) \to (P \lor Q)$ é provado em um passo por $(\to R)$ sobre o axioma, enquanto eliminar cortes em uma derivação altamente comprimida de uma tautologia proposicional pode causar explosão exponencial. Mais importante ainda, abandonar a condição da variável própria nas regras dos quantificadores quebra o teorema: em um cálculo com $(\forall R)$ irrestrita, um corte sobre $\forall x\,P(x)$ só pode ser eliminado derivando o sequente incorreto $P(a) \vdash \forall x\,P(x)$, pois a substituição inválida $a \mapsto x$ viola a evitação de captura. A prova de eliminação depende das condições laterais da variável própria exatamente nos casos dos quantificadores.

### Erro comum

Um erro comum é tratar um corte como uma única inferência que pode simplesmente ser apagada da árvore de prova. Apagar o corte deixaria uma lacuna: a conclusão da subderivação à direita depende da fórmula de corte $A$ como hipótese, e essa derivação precisa ser reconectada à prova de $A$ à esquerda. A eliminação do corte substitui o corte inserindo a prova à esquerda em cada uso de $A$ na prova à direita, e a medida de terminação deve acompanhar o posto de $A$ e a duplicação de provas.

## Conceitos relacionados

Esta aula se baseia em Cálculo de sequentes. Ela fornece a base para as provas de consistência da aritmética de Peano e para a análise da teoria da prova de teorias de primeira ordem, incluindo os teoremas da incompletude de Gödel.
