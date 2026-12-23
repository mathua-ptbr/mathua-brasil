# Invariantes de laço

Um invariante de laço é uma afirmação verdadeira antes do laço, preservada por cada iteração e forte o suficiente na saída para provar a pós-condição. É a ferramenta padrão para provar a correção de algoritmos iterativos.

## Inicialização

O invariante deve valer antes da primeira iteração. Para uma busca em um vetor, os limites do intervalo começam no vetor completo.

## Preservação

Supondo o invariante antes de uma iteração, o corpo deve restabelecê-lo depois. Este é o passo indutivo da prova de correção.

## Terminação

Na saída, o invariante e a negação da condição de parada do laço implicam juntos a pós-condição. Um argumento separado mostra que o laço termina.

Para verificar seu entendimento, enuncie o invariante, suponha-o antes do corpo e combine-o com a condição de saída.

Um invariante é uma hipótese de indução carregada ao longo do laço. A inicialização é o caso base, a preservação é o passo indutivo, e a saída combina o invariante com a condição de parada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
