# Dedução natural

A dedução natural modela o raciocínio matemático como uma contabilidade disciplinada de hipóteses: uma prova é uma árvore finita cujas folhas são hipóteses e cujos nós internos aplicam regras de introdução ou eliminação para cada conectivo lógico e quantificador. Diferentemente dos sistemas axiomáticos no estilo de Hilbert, a dedução natural não tem esquemas de axiomas além da reflexividade da igualdade; toda fórmula é introduzida a partir de hipóteses e descarregada pela regra correspondente. Gentzen projetou o sistema de modo que cada conectivo seja caracterizado diretamente pelo que conta como uma prova dele, fazendo com que a construção de provas espelhe o argumento matemático informal.

## Hipóteses, contextos abertos e descarga

Uma **derivação** em dedução natural é uma árvore enraizada finita de ocorrências de fórmulas (juízos $\Gamma \vdash \varphi$ quando os contextos são registrados). Cada folha é ou uma hipótese $\varphi$ ou uma instância de uma regra sem premissas, como a introdução da igualdade $t = t$. Uma hipótese pode ser **descarregada** (fechada) por uma aplicação de uma regra como a introdução da implicação, a introdução da negação ou a eliminação do existencial. Em qualquer nó, as **hipóteses abertas** são aquelas ocorrências de folhas que ainda não foram descarregadas ao longo do caminho até a raiz; uma derivação de $\varphi$ é **fechada** quando nenhuma hipótese permanece aberta.

Na notação de sequentes, $\Gamma \vdash \varphi$ significa que $\varphi$ é derivável do multiconjunto ou conjunto $\Gamma$ de hipóteses abertas, com a regra estrutural de **enfraquecimento** adicionando hipóteses não utilizadas e a **contração** identificando usos repetidos. A regra de **introdução da implicação** descarrega uma ocorrência do antecedente:
$$\frac{\Gamma, \varphi \vdash \psi}{\Gamma \vdash \varphi \to \psi}\;(\to I), \qquad \frac{\Gamma \vdash \varphi \to \psi \quad \Gamma \vdash \varphi}{\Gamma \vdash \psi}\;(\to E).$$
A conjunção tem regras no estilo de par $(\land I)$ a partir de $\varphi$ e $\psi$ e $(\land E_1)$, $(\land E_2)$ projetando cada conjuntivo. A disjunção tem regras de introdução a partir de qualquer um dos disjuntos e a regra de eliminação por **separação de casos**: de $\varphi \lor \psi$, uma derivação de $\chi$ a partir de $\varphi$ e uma derivação de $\chi$ a partir de $\psi$, conclui-se $\chi$. A negação é geralmente definida como $\varphi \to \bot$, com a explosão $\bot \vdash \chi$ ou regras explícitas de negação; a lógica clássica acrescenta a eliminação da dupla negação ou a lei do terceiro excluído.

## Normalização e a propriedade da subfórmula

Uma **fórmula maximal** em uma derivação é uma ocorrência de fórmula que é simultaneamente a conclusão de uma regra de introdução e a premissa principal da regra de eliminação correspondente, como uma implicação introduzida por $(\to I)$ e imediatamente usada por $(\to E)$, ou uma conjunção introduzida por $(\land I)$ e imediatamente projetada por $(\land E_i)$. Uma derivação é **normal** se não contém nenhuma fórmula maximal. O teorema da normalização afirma que toda derivação em dedução natural intuicionista pode ser transformada em uma derivação normal da mesma conclusão a partir de um subconjunto das mesmas hipóteses abertas.

A prova procede por indução sobre o posto da derivação ou por uma relação de reescrita que termina sobre derivações. A redução fundamental para a implicação é o passo $\beta$
$$\frac{\frac{\mathcal{D}_1}{\varphi \to \psi}\;\frac{\mathcal{D}_0}{\varphi}}{\psi} \;\rightsquigarrow\; \mathcal{D}_1[\mathcal{D}_0/\varphi],$$
em que toda hipótese descarregada $\varphi$ em $\mathcal{D}_1$ é substituída pela derivação $\mathcal{D}_0$. As conversões de comutação empurram uma regra de eliminação para além de uma separação de casos ou de uma eliminação do existencial, de modo que a premissa principal acaba por estar em forma canônica. A terminação é medida por um par lexicográfico formado pela complexidade máxima de uma fórmula de corte e pelo número de fórmulas maximais; a forma normal tem a **propriedade da subfórmula**: toda fórmula nela é uma subfórmula da conclusão ou de uma hipótese aberta.

## Exemplo resolvido e regras dos quantificadores

Considere a prova intuicionista de $\varphi \to (\psi \to \varphi)$. Comece com a hipótese $\varphi$ e a hipótese $\psi$, aplique $(\to I)$ para descarregar $\psi$ e obter $\psi \to \varphi$, depois aplique $(\to I)$ para descarregar $\varphi$ e obter $\varphi \to (\psi \to \varphi)$. A derivação já é normal porque nenhuma regra de eliminação segue uma introdução. Suas duas hipóteses são descarregadas em ordem inversa, ilustrando a disciplina de pilha: cada $(\to I)$ deve descarregar uma hipótese de folha ainda aberta naquele ponto.

Para os quantificadores, a **introdução do universal** exige que a variável própria $a$ não seja livre em nenhuma hipótese aberta:
$$\frac{\Gamma \vdash \varphi(a)}{\Gamma \vdash \forall x\,\varphi(x)}\;(\forall I), \quad a \notin \mathrm{FV}(\Gamma),$$
e a eliminação do universal substitui um termo arbitrário $t$ livre para $x$: de $\forall x\,\varphi(x)$ infere-se $\varphi(t)$. A introdução do existencial vai de $\varphi(t)$ para $\exists x\,\varphi(x)$, enquanto a eliminação do existencial tem a condição de variável própria $a \notin \mathrm{FV}(\Gamma)$ e $a \notin \mathrm{FV}(\chi)$:
$$\frac{\Gamma \vdash \exists x\,\varphi(x) \quad \Gamma, \varphi(a) \vdash \chi}{\Gamma \vdash \chi}\;(\exists E).$$

## Definição

Seja $\mathcal{L}$ uma linguagem de primeira ordem. Uma **derivação por dedução natural** de $\varphi$ a partir de um conjunto $\Gamma$ de fórmulas é uma árvore finita cuja raiz é rotulada por $\varphi$, cujas folhas são rotuladas ou por elementos de $\Gamma$ ou por instâncias de $t = t$, e tal que todo nó que não é folha é obtido de seus predecessores imediatos por uma das regras de introdução ou eliminação para $\to, \land, \lor, \bot, \forall, \exists$. Uma derivação é **fechada** se toda folha de hipótese é descarregada; então $\vdash \varphi$ é derivável. Uma derivação **normal** não tem nenhuma ocorrência que seja simultaneamente a conclusão de uma regra de introdução e a premissa principal da regra de eliminação correspondente.

## Teorema

**Correção, normalização e a propriedade da subfórmula.** Para toda estrutura de primeira ordem $\mathcal{M}$ e fórmula $\varphi$, se $\vdash \varphi$ é derivável em dedução natural clássica, então $\mathcal{M} \models \varphi$, de modo que o sistema é correto. Para a dedução natural intuicionista, toda derivação $\Gamma \vdash \varphi$ reduz-se a uma derivação normal $\Gamma' \vdash \varphi$ com $\Gamma' \subseteq \Gamma$, e toda fórmula que ocorre em uma derivação normal é uma subfórmula de $\varphi$ ou de uma fórmula em $\Gamma'$. Consequentemente, a dedução natural intuicionista é consistente: $\vdash \bot$ não tem derivação normal fechada porque $\bot$ não tem regra de introdução.

## Prova

A correção é provada por indução sobre a altura da derivação. Para $(\to I)$, suponha $\mathcal{M} \models \Gamma$ e $\mathcal{M} \models \varphi$; a hipótese de indução aplicada à subárvore $\Gamma, \varphi \vdash \psi$ dá $\mathcal{M} \models \psi$, logo $\mathcal{M} \models \varphi \to \psi$. Para $(\forall I)$, a condição de variável própria $a \notin \mathrm{FV}(\Gamma)$ significa que a hipótese de indução se aplica a toda escolha de um elemento $m \in M$ para $a$, de modo que $\mathcal{M} \models \forall x\,\varphi(x)$. As demais regras são verificadas do mesmo modo; a eliminação do existencial usa o fato de que $\mathcal{M} \models \exists x\,\varphi(x)$ fornece uma testemunha $m$ à qual se aplica a subderivação com $a \mapsto m$.

Para a normalização, defina o **posto de corte** de uma derivação como o tamanho máximo de uma fórmula maximal e seja $N$ o número de fórmulas maximais. Uma $\beta$-redução direta substitui uma fórmula maximal de tamanho $r$ por derivações de posto de corte estritamente menor, possivelmente aumentando $N$, mas diminuindo o multiconjunto de postos de corte na ordenação padrão de Dershowitz-Manna. As conversões de comutação para $\lor$ e $\exists$ movem a eliminação para acima da separação de casos sem aumentar o posto de corte e diminuem estritamente $N$ no mesmo posto de corte. Como os tamanhos são finitos e positivos, a ordem de multiconjuntos é bem fundamentada, de modo que a redução termina em uma derivação normal.

## Exemplo resolvido

Aplique as regras para derivar $\vdash ((\varphi \to \psi) \land (\psi \to \chi)) \to (\varphi \to \chi)$.
1. Suponha $(\varphi \to \psi) \land (\psi \to \chi)$.
2. Aplique $(\land E_1)$ para obter $\varphi \to \psi$ e $(\land E_2)$ para obter $\psi \to \chi$.
3. Suponha $\varphi$ e aplique $(\to E)$ com $\varphi \to \psi$ para obter $\psi$.
4. Aplique $(\to E)$ com $\psi \to \chi$ para obter $\chi$.
5. Aplique $(\to I)$ descarregando $\varphi$ para obter $\varphi \to \chi$.
6. Aplique $(\to I)$ descarregando a conjunção para obter a fórmula enunciada.

Como verificação numérica da contabilidade da árvore, uma árvore de prova binária completa com 12 folhas de hipótese e 11 nós internos de regra tem $12 + 11 = 23$ nós no total, e se 7 das folhas são descarregadas por $(\to I)$, então 5 hipóteses permanecem abertas. Cada nó interno em uma árvore binária tem exatamente dois filhos, de modo que a contagem satisfaz $L = I + 1$; assim, $L = 12$ força $I = 11$ e total de nós $2L - 1 = 23$.

## Contraexemplo

Abandonar a condição de variável própria em $(\forall I)$ torna o sistema incorreto. A partir da hipótese $P(a)$ poder-se-ia aplicar $(\forall I)$ ilegalmente para concluir $\forall x\,P(x)$ enquanto $a$ é livre na hipótese aberta. Na estrutura de um único elemento $M = \{0\}$ com $P^{\mathcal{M}} = \emptyset$, a valoração com $a^{\mathcal{M}} = 0$ satisfaz a hipótese $P(a)$, mas falsifica $\forall x\,P(x)$. A condição de variável própria $a \notin \mathrm{FV}(\Gamma)$ é, portanto, necessária, e não uma mera conveniência.

### Erro comum

Um erro frequente dos estudantes é descarregar uma hipótese que nunca foi de fato usada, ou descarregar duas ocorrências com um único $(\to I)$ quando apenas uma está aberta. Cada $(\to I)$ descarrega exatamente uma ocorrência de hipótese aberta do antecedente; na dedução natural como árvore, a folha cancelada deve estar na subderivação acima dessa inferência e não pode ser cancelada duas vezes. Na notação de sequentes, a mesma disciplina é registrada removendo exatamente uma cópia de $\varphi$ do contexto $\Gamma, \varphi$.

## Conceitos relacionados

Esta lição baseia-se em Prova por casos. Ela fornece a base para o Cálculo de sequentes e a correspondência de Curry-Howard.
