# Complexidade amostral do aprendizado

A complexidade amostral é o número de exemplos necessários para atingir uma meta de erro e confiança. Ela converte uma garantia de aprendizado em um requisito de dados.

## O crescimento

O limitante cresce com a capacidade e com \(1/\epsilon\). A confiança entra por meio de um logaritmo de \(1/\delta\).

## Classes finitas

Para uma classe de tamanho \(N\), o limitante é proporcional a \(\log N\). Não é necessário enumerar a classe, apenas contá-la.

## Classes infinitas

Classes infinitas usam a dimensão VC ou a complexidade de Rademacher no lugar do logaritmo. A forma do limitante permanece a mesma.

Para verificar sua compreensão, inverta épsilon, conte a classe e substitua a contagem.

A complexidade amostral é a capacidade dividida pela precisão, com a confiança por cima.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
