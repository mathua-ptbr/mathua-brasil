# Cadeias de Markov

**Cadeia de Markov:** uma sequência de estados na qual o próximo estado depende apenas do estado presente e não do histórico anterior.

## A propriedade de Markov

Condicionalmente ao estado presente, o futuro é independente do passado. Essa única hipótese é o que torna o comportamento de longo prazo tratável: toda a estrutura de transição é capturada pelas probabilidades de um passo entre os estados. As cadeias são os modelos mais simples de dependência ao longo do tempo e o ponto de partida para a teoria dos processos estocásticos.

## Resolvido: uma transição de dois passos

Uma cadeia de dois estados tem probabilidades de um passo a partir do estado zero de zero vírgula seis para si mesmo e zero vírgula quatro para o estado um, e a partir do estado um de zero vírgula sete para si mesmo. A chance de estar no estado um dois passos após começar no estado zero é a soma sobre o estado intermediário, zero vírgula seis vezes zero vírgula quatro mais zero vírgula quatro vezes zero vírgula sete, que é 0,52. Toda probabilidade de dois passos é uma soma de produtos como esses.

## A matriz de transição

Reunindo as probabilidades de um passo em uma matriz, com as linhas indexadas pelo estado atual e as colunas pelo próximo, obtém-se uma matriz cujas linhas somam um. A estocasticidade das linhas é exatamente a afirmação de que, a partir de qualquer estado, a cadeia deve ir a algum lugar. As potências dessa matriz fornecem as probabilidades de transição em vários passos.
