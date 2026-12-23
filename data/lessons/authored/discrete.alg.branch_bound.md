# Busca por branch-and-bound

A busca por branch-and-bound procura um ótimo ramificando nas decisões e limitando o melhor valor que qualquer conclusão de um nó pode alcançar. Um nó é descartado quando seu limite não consegue superar o incumbente.

## Limitante

Cada nó carrega um limitante otimista: o melhor valor alcançável se todas as escolhas restantes fossem perfeitas. Uma relaxação, como ignorar uma restrição, fornece um.

## Poda pelo limitante

Mantenha um incumbente, a melhor solução viável conhecida. Um nó cujo limitante não é melhor que o incumbente não pode conter uma solução melhor e é descartado.

## Ordem de ramificação

Explorar primeiro o filho mais promissor eleva o incumbente cedo, o que poda mais da árvore restante.

Para verificar sua compreensão, construa um limitante otimista, mantenha o melhor valor viável e ordene os filhos pelo limitante.

A busca por branch-and-bound é exata, ao contrário de uma heurística, porque o limitante é otimista. Se ele estiver errado na direção insegura, a busca pode descartar o ótimo verdadeiro.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
