# Gradient boosting

O gradient boosting constrói um modelo aditivo ajustando cada nova árvore ao resíduo do modelo atual.

## Resíduos

O resíduo é o valor-alvo menos a previsão atual. Um novo aprendiz fraco é ajustado a esse resíduo. O resíduo mede a parte do valor-alvo que o modelo atual não explicou.

## Taxa de aprendizado

A nova árvore é adicionada com uma taxa de aprendizado. Uma taxa de um meio adiciona metade do resíduo ajustado. Uma taxa menor dá um passo mais curto e geralmente precisa de mais árvores.

## O modelo aditivo

Após várias árvores, a previsão é o valor base mais a soma das saídas escalonadas das árvores. A previsão final é, portanto, uma combinação aditiva. A ordem das árvores importa apenas pelos resíduos que elas ajustam.

As três seções formam uma cadeia: a primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado em contexto.

Uma resposta completa nomeia a relação, substitui as quantidades da questão e enuncia o resultado na linguagem do conceito. Quando houver um segundo cálculo disponível, compare os dois resultados antes de prosseguir.
