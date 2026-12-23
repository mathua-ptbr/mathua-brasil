# Entropia de Shannon

A entropia de Shannon mede a surpresa média de uma fonte. Ela é o valor esperado do logaritmo negativo da probabilidade do símbolo e limita o melhor comprimento possível de um código de prefixo.

## A definição

Para probabilidades \(p_i\), a entropia é \(H=-\sum p_i\log_2 p_i\) bits. Uma moeda honesta tem um bit e um símbolo certo tem nenhum.

## Unidades

Logaritmos na base dois medem bits, logaritmos naturais medem nats, e os dois diferem pela constante \(\ln 2\).

## O limite da codificação

Qualquer código de prefixo tem comprimento médio de pelo menos \(H\), e a codificação de Huffman fica a menos de um bit desse valor.

Para verificar seu entendimento, pondere pela probabilidade, escolha a base do logaritmo e compare o comprimento médio.

A entropia é uma propriedade da fonte, não de um código específico. Ela estabelece o piso que todo código sem perdas deve respeitar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
