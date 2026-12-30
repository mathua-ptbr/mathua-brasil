# O problema da mochila

O problema da mochila escolhe itens com pesos e valores para maximizar o valor total sob uma capacidade de peso. É o programa inteiro padrão com uma única restrição, e sua relaxação fracionária é resolvida tomando os itens na ordem do valor por peso. A diferença entre as respostas fracionária e inteira é a lacuna de integralidade da instância.

## Resolvendo uma instância pequena

Para poucos itens, enumere os subconjuntos que cabem na capacidade e tome o maior valor. A enumeração é finita e exata, e expõe o compromisso entre valor e peso. Para instâncias maiores, a programação dinâmica sobre as capacidades substitui a enumeração.

## Lendo uma tabela de programação dinâmica

A tabela tem uma linha por item e uma coluna por capacidade. Cada entrada é o melhor valor usando os itens até ali dentro daquela capacidade. A recorrência ou pula o item ou o toma e soma o valor da linha acima na capacidade reduzida. A entrada final é o ótimo.

## Testando um limitante fracionário

Ordene os itens pelo valor por unidade de peso, tome itens inteiros até a capacidade ficar quase cheia e então tome uma fração do próximo. O resultado é o ótimo da relaxação linear e um limitante superior para o ótimo inteiro. A lacuna em relação à melhor solução inteira mede quanto custa a indivisibilidade.

A mochila é pequena o suficiente para ser resolvida à mão e rica o suficiente para mostrar relaxação, programação dinâmica e a lacuna de integralidade em um único modelo.
