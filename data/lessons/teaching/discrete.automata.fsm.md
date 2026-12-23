# Máquinas de Estados Finitos

## Estados e Transições

Uma máquina de estados finitos tem um conjunto finito de estados, um alfabeto de entrada e uma função de transição que associa um estado e um símbolo de entrada a um novo estado. Alguns estados são designados como de aceitação.

A máquina lê uma cadeia de entrada um símbolo por vez, começando no estado inicial. A cadeia é aceita quando a máquina termina em um estado de aceitação.

Todo o comportamento é determinado pela tabela de transição, portanto duas máquinas são equivalentes quando suas tabelas produzem a mesma resposta de aceitação ou rejeição para toda cadeia.

## Executando uma Máquina

Para executar uma máquina, siga a seta para cada símbolo de entrada e registre o estado após cada passo. Um projeto comum conta posições módulo um número fixo, de modo que o estado após k passos é o estado inicial mais k módulo o módulo.

O número de estados é fixado pelo projeto, não pelo comprimento da entrada. É isso que separa os autômatos finitos das máquinas com memória ilimitada.

Diagramas e tabelas são duas visões da mesma função de transição.

## Contando Estados e Cadeias

O produto de duas máquinas tem um estado para cada par de estados, portanto sua contagem de estados é o produto das duas contagens de estados. O número de cadeias de comprimento n sobre um alfabeto de tamanho a é a elevado à potência n.

As contagens de aceitação dependem da estrutura de transição. Para um contador módulo com um único estado de aceitação, exatamente uma classe de resto é aceita em cada comprimento.

Essas contagens explicam por que os autômatos finitos são úteis para correspondência de padrões e verificação de protocolos.
