# Esparsidade em otimização

Um modelo esparso tem coeficientes majoritariamente nulos. Armazenar apenas os não nulos torna grandes problemas tratáveis.

## Não nulos

Uma matriz esparsa armazena suas entradas não nulas com seus índices de linha e coluna. A contagem de não nulos, e não o número de linhas vezes o número de colunas, define o custo.

## Armazenamento

O armazenamento por coordenadas guarda uma tripla por não nulo. O armazenamento comprimido guarda os valores mais um índice por coluna, o que é menor e mais rápido de percorrer.

## Trabalho

Um produto matriz-vetor esparso toca cada não nulo uma vez. Seu custo é proporcional à contagem de não nulos, e é por isso que um método denso se torna acessível em um modelo esparso.

Para verificar sua compreensão, conte os não nulos, dimensione o armazenamento por coordenadas e calcule o custo de um produto.

A esparsidade é a estrutura que faz um grande problema parecer pequeno.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
