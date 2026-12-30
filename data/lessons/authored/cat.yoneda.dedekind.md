# Completamento de Dedekind-MacNeille via Yoneda

O completamento de Dedekind-MacNeille imerge um poset em sua menor reticulado completo e pode ser descrito como um mergulho de Yoneda restrito para categorias de ordem. Para um reticulado finito, o completamento é o próprio reticulado, enquanto para um poset finito o completamento é o reticulado dos cortes de MacNeille. Esta lição define cortes, calcula completamentos de reticulados booleanos e produtos com cadeias e distingue cortes principais e próprios.

## Definição e notação

Uma **conexão de Galois** entre posets $P$ e $Q$ é um par de aplicações que preservam a ordem $f:P\to Q$ e $g:Q\to P$ com $f(p)\le q$ se e somente se $p\le g(q)$. Um **corte de MacNeille** ou subconjunto fechado de um poset $P$ é um subconjunto $A$ tal que $A=A^{ul}$, onde $A^u$ é o conjunto das cotas superiores de $A$ e $A^l$ é o conjunto das cotas inferiores. O **completamento de Dedekind-MacNeille** de $P$ é o reticulado completo de tais cortes ordenado por inclusão.

## Completamento de MacNeille e reticulados finitos

O completamento de Dedekind-MacNeille de um reticulado completo $L$ é o próprio $L$: cada elemento $a\in L$ corresponde ao corte principal $\{x:x\le a\}$ e a aplicação $a\mapsto\{x:x\le a\}$ é um isomorfismo de reticulados completos. Para um produto finito de um reticulado booleano $B_n$ (subconjuntos de um conjunto de $n$ elementos) e uma cadeia $C_m$ com $m$ elementos, o reticulado já é finito e, portanto, completo, e tem $2^n\cdot m$ elementos.

## Reticulados booleanos e cortes

O reticulado booleano $B_n$ de todos os subconjuntos de um conjunto de $n$ elementos é um reticulado completo, então seu completamento de MacNeille tem exatamente $2^n$ elementos. Concretamente, cada subconjunto $A\subseteq X$ é o corte principal do próprio elemento $A$ e nenhum novo subconjunto de $B_n$ é adicionado, pois todos os supremos e ínfimos já existem em $B_n$. Este é o protótipo finito da construção de Dedekind-MacNeille dos números reais a partir dos racionais, onde novos cortes aparecem porque a ordem dos racionais não é completa.

## Cortes principais e próprios

Um corte é **principal** quando é da forma $\{x:x\le a\}$ para algum elemento $a$ do poset original. Em um reticulado completo, cada elemento dá um corte principal e todo corte é principal. Para $B_n$, há $2^n$ cortes principais correspondentes a todos os subconjuntos. Entre estes, o subconjunto vazio e o conjunto todo são os dois cortes triviais, restando $2^n-2$ cortes próprios não vazios.

## Teorema e esboço de prova

**Proposição.** Para um reticulado finito $L$, o completamento de Dedekind-MacNeille de $L$ é isomorfo a $L$ e seus elementos correspondem a cortes principais.

- Prova. Em um reticulado completo, cada subconjunto $A\subseteq L$ tem menor cota superior $\bigvee A$ e maior cota inferior $\bigwedge A$. A conexão de Galois dá $A^{ul}=\{x:x\le\bigwedge A^u\}$; usando $\bigwedge\{u:a\le u\text{ para todo }a\in A\}=\bigvee A$, obtém-se $A^{ul}=\{x:x\le\bigvee A\}$, que é o ideal principal gerado por $\bigvee A$. Assim, todo corte é principal e a aplicação $a\mapsto\{x:x\le a\}$ é uma bijeção entre $L$ e o reticulado de cortes que preserva a ordem e todos os supremos e ínfimos.

## Exemplo resolvido

No reticulado booleano sobre um conjunto de 3 elementos, o completamento tem $2^3=8$ elementos. O produto $B_2\times C_3$ tem $2^2\cdot3=12$ elementos e é seu próprio completamento de MacNeille. Em $B_3$ há $8-2=6$ cortes próprios não vazios, todos principais, dados pelos seis subconjuntos próprios não vazios do conjunto de 3 elementos.

## Contraexemplo e erro comum

O completamento de Dedekind-MacNeille de um poset pode acrescentar estritamente elementos quando o poset não é completo. Para os números racionais com a ordem usual, o completamento é o reticulado de cortes que representam os números reais mais os dois cortes infinitos, e os números irracionais surgem como novos cortes não principais. Portanto, o fato válido para reticulados finitos de que o completamento é o reticulado original é especial à completude.

### Erro comum

Um erro comum é pensar que todo subconjunto de um poset é um corte de MacNeille. Um subconjunto $A$ é um corte somente quando é igual a $A^{ul}$; em um poset não completo, muitos subconjuntos falham nessa condição de fechamento e precisam ser fechados antes de se tornarem elementos do completamento. Além disso, excluir os cortes vazio e total é apenas uma convenção sobre cortes próprios, não faz parte da definição do completamento.

## Conceitos relacionados

Esta lição se baseia em conexões de Galois e no mergulho de Yoneda. Ela leva a operadores de fechamento, locales, análise formal de conceitos e ao completamento de categorias via pré-feixes.
