# O número acromático

O número acromático é a maior quantidade de cores em uma coloração própria em que cada par de cores aparece em uma aresta.

## Colorações completas

Uma coloração completa usa cada par de classes de cores em pelo menos uma aresta. O número acromático \(\psi(G)\) é o número máximo de cores em uma coloração completa.

## O requisito de arestas

Com \(k\) classes de cores há \(\binom{k}{2}\) pares, e cada par precisa de uma aresta distinta. Uma coloração completa com \(k\) cores, portanto, precisa de pelo menos \(\binom{k}{2}\) arestas.

## Valores

O grafo completo \(K_n\) tem \(\psi=n\). Um caminho com \(n\) vértices tem \(\psi=\lfloor (n+1)/2\rfloor\), e uma estrela tem \(\psi=2\). Um ciclo com \(n\) vértices tem \(\psi=\lfloor n/2\rfloor\) para \(n\ge 4\).

Para verificar sua compreensão, faça uma coloração própria, conte os pares de cores e colore um grafo completo.

As colorações completas equilibram duas exigências: muitas classes e uma aresta para cada par delas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
