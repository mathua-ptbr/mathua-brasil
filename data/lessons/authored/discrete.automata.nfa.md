# Autômatos finitos não determinísticos

Um autômato finito não determinístico pode ter várias transições para um mesmo símbolo e pode mudar de estado sem ler entrada. A determinização o transforma em um AFD equivalente.

## Estados e transições

Um AFN tem um conjunto finito de estados, um alfabeto, uma relação de transição e um conjunto de estados de aceitação. Uma relação de transição pode oferecer zero, um ou vários próximos estados. Arestas épsilon permitem uma mudança de estado sem consumir uma letra.

## Construção de subconjuntos

A construção de subconjuntos começa pelo fecho épsilon do estado inicial. Cada letra move todos os estados do subconjunto atual e, em seguida, fecha o resultado sob as arestas épsilon. Os subconjuntos alcançáveis tornam-se os estados de um AFD equivalente.

## Pertencimento e fechos épsilon

Uma cadeia é aceita quando alguma execução termina em um estado de aceitação. Simular todas as execuções ao mesmo tempo significa carregar um conjunto de estados e fechá-lo após cada letra. O fecho épsilon é o conjunto de estados alcançáveis apenas por arestas épsilon.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza a computação e a terceira lê o resultado em contexto. A prática pede uma família de cada seção para que os três movimentos permaneçam conectados.
