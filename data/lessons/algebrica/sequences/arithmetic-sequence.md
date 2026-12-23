> Conteúdo adaptado de [Algebrica](https://algebrica.org/arithmetic-sequence/), CC BY-NC 4.0

## O que é uma progressão aritmética

Uma [sequência](<../sequences>) \( a_n \) é chamada de **progressão aritmética** (ou PA) se for composta por números dispostos de tal forma que a diferença entre qualquer termo e o anterior seja constante. Ela é caracterizada por termos da forma:

\[a_1, a_2, \dots, a_n \quad \text{com} \quad a_n - a_{n-1} = d\]

  * Por convenção, o primeiro termo de uma progressão aritmética geralmente é indexado com \( n = 1.\)
  * \( d \) representa a diferença entre dois termos consecutivos de uma progressão aritmética e é conhecida como razão.
  * Se \( d > 0 \), a progressão é crescente.
  * Se \( d < 0 \), a progressão é decrescente.
  * Se \( d = 0 \), a progressão é constante.


Consideremos, por exemplo, a sequência dos números pares não negativos:

![](/diagrams/algebrica/arithmetic-sequence.png)


Uma progressão aritmética também pode ser definida por meio de uma fórmula recursiva:

\[a_n = a_1 + n \cdot d \quad \text{onde } a_1, d \in \mathbb{R} \]

![](/diagrams/algebrica/arithmetic-sequence-2.png)

Uma progressão aritmética apresenta um padrão característico em degraus, em que a altura de cada degrau corresponde à razão entre termos consecutivos da sequência.


Em uma progressão aritmética, cada termo \( a_n \) é obtido somando o primeiro termo \( a_1 \) ao produto da razão \( d \) por \( (n - 1) \). Isso fornece a fórmula geral do \( n \)-ésimo termo:

\[a_n = a_1 + (n - 1) \cdot d \quad \text{para } n \geq 1 \]

Essa fórmula permite calcular qualquer termo da sequência diretamente, sem listar todos os anteriores.

## Exemplo

Vamos definir uma progressão aritmética com primeiro termo \( a_1 = 2 \) e razão \( d = 3 \). Usamos a fórmula:

\[a_n = a_1 + (n - 1) \cdot d \]

Substituímos os valores:

\[a_n = 2 + (n - 1) \cdot 3 \]

Agora calculamos os primeiros termos:

  * \( a_1 = 2 \)
  * \( a_2 = 2 + 1 \cdot 3 = 5 \)
  * \( a_3 = 2 + 2 \cdot 3 = 8 \)
  * \( a_4 = 2 + 3 \cdot 3 = 11 \)
  * \( a_5 = 2 + 4 \cdot 3 = 14 \)


A sequência resultante é:  
\[2,\ 5,\ 8,\ 11,\ 14,\ \dots \]

## Soma dos \(n\) termos de uma progressão aritmética

A soma \( S_n \) dos primeiros \( n \) termos \( a_1, a_2, \dots, a_n \) de uma progressão aritmética é igual ao produto de \( n \) pela média do primeiro e do último termo:

\[S_n = n \cdot \frac{a_1 + a_n}{2} \]

Essa fórmula permite calcular rapidamente a soma total de um número finito de termos de uma progressão aritmética. Por exemplo, considere a progressão aritmética dos números pares não negativos:  
\[2,\ 4,\ 6,\ 8,\ 10 \]

Queremos calcular a soma dos 5 primeiros termos \( (n = 5).\) Usando a fórmula, temos:  
\[S_5 = 5 \cdot \frac{2 + 10}{2} = 5 \cdot 6 = 30 \]

##### Isso ilustra o mesmo raciocínio por trás do truque de Gauss: ao emparelhar o primeiro e o último termo, você pode calcular rapidamente a soma total de uma progressão aritmética.
