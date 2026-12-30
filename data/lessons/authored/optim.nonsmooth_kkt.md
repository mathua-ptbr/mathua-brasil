# Condições KKT sem suavidade

Sem diferenciabilidade, a condição de gradiente das KKT torna-se uma inclusão. O zero deve estar na soma do subdiferencial do objetivo com as normais das restrições.

## Subdiferenciais nas KKT

Cada termo não suave contribui com um conjunto em vez de um vetor. A condição de estacionariedade pergunta se os conjuntos podem se combinar para conter o zero.

## A inclusão

A soma dos subdiferenciais mais as normais das restrições ponderadas pelos multiplicadores deve conter o zero. Uma única escolha de cada conjunto é suficiente para testemunhá-la.

## Verificando um ponto

Um candidato é verificado encontrando-se um subgradiente de cada conjunto que satisfaça a inclusão. O fracasso significa que tal escolha não existe, logo o ponto não é ótimo.

Para verificar seu entendimento, liste os subgradientes de cada termo, escolha um elemento de cada conjunto e verifique cada restrição ativa.

A inclusão é mais difícil de verificar do que uma equação porque é existencial. Instâncias pequenas são verificadas enumerando-se as peças ativas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
