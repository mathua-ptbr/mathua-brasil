# O número de Grundy

O número de Grundy é a maior quantidade de cores que uma coloração gulosa pode ser forçada a usar.

## Coloração gulosa

Uma coloração gulosa percorre os vértices em uma ordem fixa e atribui a cada vértice a menor cor não usada por um vizinho anterior. Ordens diferentes podem produzir quantidades diferentes de cores.

## A definição

O número de Grundy \(\Gamma(G)\) é o número máximo de cores sobre todas as ordens dos vértices. Toda classe de cor é não vazia, e a cor \(i\) só é usada quando um vizinho já carrega todas as cores abaixo de \(i\).

## Valores

O grafo completo \(K_n\) tem \(\Gamma=n\) para qualquer ordem. Um caminho com pelo menos dois vértices tem \(\Gamma=2\), e um grafo bipartido completo tem \(\Gamma=2\). Remover uma aresta de \(K_n\) reduz o número de Grundy para \(n-1\).

Para verificar seu entendimento, ordene os vértices, maximize sobre as ordens e colora um grafo completo.

O número de Grundy mede o quão mal uma coloração gulosa pode se comportar, não quantas cores o grafo precisa.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
