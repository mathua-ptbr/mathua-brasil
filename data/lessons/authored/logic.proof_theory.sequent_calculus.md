# Cálculo de sequentes

O cálculo de sequentes reescreve a dedução natural como um cálculo simétrico de **sequentes** $\Gamma \vdash \Delta$, em que $\Gamma$ é o multiconjunto de fórmulas disponíveis como hipóteses e $\Delta$ é o multiconjunto de fórmulas que podem ser concluídas. A simetria entre os lados esquerdo e direito faz com que as regras de introdução de cada conectivo pareçam duais, e expõe regras estruturais como enfraquecimento, contração e corte como objetos de primeira classe. Gentzen introduziu o sistema para analisar a consistência e a estrutura combinatória das provas por meio da eliminação do corte.

## Sequentes, regras estruturais e axiomas iniciais

Um **sequente** sobre uma linguagem de primeira ordem $\mathcal{L}$ é uma expressão $\Gamma \vdash \Delta$ em que $\Gamma$ e $\Delta$ são multiconjuntos finitos de fórmulas de $\mathcal{L}$. Sua leitura pretendida é que a conjunção das fórmulas em $\Gamma$ implica a disjunção das fórmulas em $\Delta$. No cálculo de sequentes clássico, os axiomas de identidade são
$$\overline{\Gamma, A \vdash \Delta, A} \qquad \text{e} \qquad \overline{\Gamma, \bot \vdash \Delta},$$
com $A$ uma fórmula atômica; o segundo axioma às vezes é substituído por uma regra para a negação. As **regras estruturais** são o enfraquecimento (acrescentar uma fórmula em qualquer dos lados), a contração (eliminar uma ocorrência duplicada em qualquer dos lados), a troca (reordenar) e a regra do corte
$$\frac{\Gamma \vdash \Delta, A \qquad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}\;(\mathrm{Cut}).$$
O corte expressa a transitividade da implicação: um lema $A$ provado à direita é usado como hipótese à esquerda.

Na versão intuicionista, apenas o lado direito tem no máximo uma fórmula, escrito $\Gamma \vdash A$ ou $\Gamma \vdash\;\;$, e as regras estruturais são restringidas de acordo. Em uma prova **sem corte**, toda inferência que não seja axioma é uma regra de introdução à esquerda ou à direita para um conectivo ou quantificador; a regra do corte nunca é usada.

## Regras de introdução à esquerda e à direita

As regras clássicas são simétricas entre os dois lados do símbolo de dedução. Para a conjunção,
$$\frac{\Gamma, A, B \vdash \Delta}{\Gamma, A \land B \vdash \Delta}\;(\land L), \qquad
\frac{\Gamma \vdash \Delta, A \quad \Gamma \vdash \Delta, B}{\Gamma \vdash \Delta, A \land B}\;(\land R).$$
Para a disjunção,
$$\frac{\Gamma, A \vdash \Delta \quad \Gamma, B \vdash \Delta}{\Gamma, A \lor B \vdash \Delta}\;(\lor L), \qquad
\frac{\Gamma \vdash \Delta, A}{\Gamma \vdash \Delta, A \lor B}\;(\lor R_1), \qquad
\frac{\Gamma \vdash \Delta, B}{\Gamma \vdash \Delta, A \lor B}\;(\lor R_2).$$
A implicação é introduzida à esquerda e à direita por
$$\frac{\Gamma \vdash \Delta, A \quad \Gamma, B \vdash \Delta}{\Gamma, A \to B \vdash \Delta}\;(\to L), \qquad
\frac{\Gamma, A \vdash \Delta, B}{\Gamma \vdash \Delta, A \to B}\;(\to R).$$
A negação é primitiva ou definida como $A \to \bot$; as regras dos quantificadores carregam as condições laterais usuais de variável própria, por exemplo
$$\frac{\Gamma \vdash \Delta, A(a)}{\Gamma \vdash \Delta, \forall x\,A(x)}\;(\forall R), \quad a \notin \mathrm{FV}(\Gamma,\Delta),$$
e, dualmente, $(\forall L)$ substitui um termo arbitrário $t$ livre por $x$ em $A(x)$.

## Árvores de prova, alturas e derivações sem corte

Uma **prova** de $\Gamma \vdash \Delta$ é uma árvore finita com raiz cujas folhas são axiomas e cujos nós internos são instâncias de inferência. A **altura** de uma prova é o número máximo de nós de inferência em um ramo de uma folha até a raiz, e o **tamanho** é o número total de sequentes na árvore. Se toda inferência tem no máximo $b$ premissas, uma árvore completa de altura $h$ tem no máximo $b^h$ ramos; no caso binário, tem exatamente $2^h$ folhas quando todo ramo atinge a altura $h$.

Uma propriedade fundamental de uma derivação sem corte é a **propriedade da subfórmula**: toda fórmula que aparece em qualquer lugar da derivação é uma subfórmula de alguma fórmula do sequente de conclusão. Isso falha para o corte porque a fórmula de corte $A$ desaparece no corte; sua prova pode envolver desvios arbitrários. A eliminação do corte remove o desvio e restaura a propriedade da subfórmula, da qual decorrem a consistência e a interpolação.

## Definição

Seja $\mathcal{L}$ uma linguagem de primeira ordem. Uma **derivação no cálculo de sequentes** é uma árvore finita de sequentes em que toda folha é um axioma $\Gamma, A \vdash \Delta, A$ (com $A$ atômica) ou $\Gamma, \bot \vdash \Delta$ e todo nó interno é obtido por uma das regras estruturais, pela regra do corte ou pelas regras de introdução à esquerda e à direita para os conectivos e quantificadores, com as condições de variável própria impostas para $(\forall R)$ e $(\exists L)$. Uma derivação é **sem corte** se nenhum nó interno usa $(\mathrm{Cut})$.

## Teorema

**Eliminação do corte para o cálculo de sequentes de primeira ordem.** Se um sequente $\Gamma \vdash \Delta$ tem uma derivação no cálculo de sequentes clássico de primeira ordem, então ele tem uma derivação sem corte. O mesmo enunciado vale para o cálculo de sequentes intuicionista com no máximo uma fórmula à direita. Além disso, a prova sem corte pode ser tomada com a propriedade da subfórmula, e o cálculo sem corte prova exatamente os mesmos sequentes que o cálculo com corte.

## Demonstração

A demonstração padrão associa a cada derivação um **posto de corte** finito igual ao tamanho máximo (número de conectivos e quantificadores) de uma fórmula de corte, e prova o enunciado por indução dupla sobre o posto de corte e sobre a soma das alturas das subderivações acima do corte mais alto. Suponha que uma derivação termine com um corte em $A$:
$$\frac{\Gamma \vdash \Delta, A \qquad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}.$$
Se $A$ não é principal na subderivação à esquerda, permute o corte para cima, ultrapassando a última inferência dessa subderivação, produzindo cortes sobre a mesma fórmula com somas de alturas estritamente menores. Se $A$ é principal em ambas as subderivações, por exemplo $A = B \land C$, a conclusão à esquerda veio de $(\land R)$ sobre $B$ e $C$, enquanto a direita usou $(\land L)$; substitua o corte por cortes sobre as fórmulas estritamente menores $B$ e $C$. Para $A = B \to C$, o caso-chave usa cortes sobre $B$ e $C$ após combinar a introdução à direita de $B \to C$ com a regra da implicação à esquerda. Os casos dos quantificadores baixam o posto substituindo o termo testemunha e aplicando a condição de variável própria para renomear variáveis ligadas. Todo caso baixa estritamente o par lexicográfico formado pelo posto de corte e pela soma das alturas, que são números naturais, de modo que a indução termina.

## Exemplo resolvido

Derive o sequente $A \lor B \vdash B \lor A$ de modo sem corte. Comece com os dois axiomas de identidade $A \vdash A$ e $B \vdash B$. Aplique enfraquecimento para obter $B \vdash A, B$ e $A \vdash A, B$ conforme necessário. Aplique $(\lor R_2)$ a $A \vdash A, B$ para obter $A \vdash A, B \lor A$, e aplique $(\lor R_1)$ a $B \vdash A, B$ para obter $B \vdash A, B \lor A$. Agora aplique $(\lor L)$ a essas duas derivações com fórmula principal $A \lor B$ para concluir $A \lor B \vdash A, B \lor A$. Por fim, aplique contração à direita se $A$ não for desejada, ou tome a derivação mais direta que produz $A \lor B \vdash B \lor A$ mantendo apenas $B \lor A$ à direita após enfraquecer $A$. Contando a árvore binária: uma árvore de prova completa sem corte de altura 3 com duas premissas por inferência tem $2^3 = 8$ folhas e $1 + 2 + 4 = 7$ nós internos de inferência, de modo que contém 15 sequentes no total. Uma prova com 9 folhas de axioma tem 8 nós internos e 17 sequentes pela identidade da árvore binária completa.

## Contraexemplo

A eliminação do corte falha se a regra de contração for descartada enquanto a regra do corte é mantida, ou se a condição de variável própria for omitida. Para uma demonstração simples do problema da variável própria, omitir $a \notin \mathrm{FV}(\Gamma,\Delta)$ em $(\forall R)$ prova o sequente inválido $P(a) \vdash \forall x\,P(x)$: aplique $(\forall R)$ ao axioma $P(a) \vdash P(a)$ e desloque o $a$ livre para debaixo do quantificador. Na estrutura com domínio $\{0, 1\}$ em que $P$ vale apenas em 0, a atribuição $a = 0$ satisfaz a premissa $P(a)$ enquanto $\forall x\,P(x)$ é falsa. A condição lateral impede tanto essa inferência incorreta quanto o colapso correspondente do argumento de eliminação do corte.

### Erro comum

Os estudantes frequentemente escrevem a regra do corte com as duas fórmulas intermediárias $A$ em posições trocadas, ou aplicam uma regra à direita a uma fórmula do lado esquerdo do símbolo de dedução. Em $\frac{\Gamma \vdash \Delta, A \quad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}$, a fórmula principal $A$ deve estar à direita na primeira premissa e à esquerda na segunda, e os contextos devem ser combinados, e não identificados. Acompanhar qual lado do símbolo de dedução cada ocorrência ocupa é a principal disciplina de escrituração do cálculo.

## Conceitos relacionados

Esta aula se baseia na Dedução natural. Ela fornece a base para a Eliminação do corte e os teoremas da incompletude de Gödel por meio da análise de provas formais.
