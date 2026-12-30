# Grafos causais

Um grafo causal codifica quais variáveis influenciam diretamente quais outras. Suas arestas são direcionadas, e seus caminhos carregam as suposições que tornam possível o ajuste.

## A estrutura

Um grafo com \(n\) nós tem no máximo \(n(n-1)\) arestas direcionadas. Um grafo causal deve ser acíclico.

## Caminhos

Um caminho direcionado segue as setas, e um caminho de porta dos fundos não. Separar os dois tipos é o primeiro passo de todo argumento de ajuste.

## d-separação

Dois conjuntos são d-separados quando todo caminho entre eles está bloqueado. Condicionar a um colisor bloqueia um caminho em vez de abri-lo.

Para verificar seu entendimento, conte os nós, siga as setas e bloqueie um caminho.

O grafo é a suposição, e toda afirmação posterior é relativa a ele.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
