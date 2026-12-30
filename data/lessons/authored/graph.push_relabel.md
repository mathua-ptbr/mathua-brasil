# O algoritmo push-relabel

O push-relabel trabalha com um pré-fluxo que pode violar a conservação e o repara com operações locais de push e relabel.

## Pré-fluxo e rótulos

O algoritmo satura todas as arestas que saem da fonte e, em seguida, mantém um rótulo de altura em cada vértice. O fluxo pode entrar em um vértice mais rápido do que sai, de modo que a conservação é temporariamente violada.

## Push e relabel

Um push envia fluxo ao longo de uma aresta para um vértice um nível abaixo. Quando não existe tal aresta, um relabel eleva o vértice acima de seu vizinho mais baixo, e o excesso acaba retornando à fonte ou chegando ao sumidouro.

## A complexidade

Cada vértice é rotulado no máximo \(2V-1\) vezes, e a implementação ingênua executa em \(O(V^2E)\). A regra de seleção do rótulo mais alto e a heurística de lacuna tornam o algoritmo rápido na prática.

Para verificar sua compreensão, sature as arestas da fonte, faça pushes ladeira abaixo e limite os relabels.

Relaxe a conservação em um pré-fluxo e depois o repare com pushes que seguem uma função de altura.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
