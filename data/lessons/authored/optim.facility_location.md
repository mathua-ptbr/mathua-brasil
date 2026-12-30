# Localização de instalações

A localização de instalações escolhe quais instalações abrir e qual instalação aberta atende cada cliente. Os custos de abertura são fixos, os custos de atribuição são lineares e todo cliente deve ser atendido.

## A formulação

Uma variável binária abre uma instalação e uma variável contínua atribui a demanda. A restrição de ligação proíbe a atribuição a uma instalação fechada, que é o único ponto em que os dois tipos de variável interagem.

## A força da relaxação

A relaxação básica é fraca porque um cliente pode dividir a demanda entre várias instalações. Acrescentar uma restrição de que cada cliente seja atribuído ao menos uma vez, ainda que a demanda já esteja coberta, aperta consideravelmente o limitante.

## O caso sem capacidade

Sem capacidade, o problema continua sendo NP-difícil, mas a relaxação linear frequentemente chega perto do ótimo inteiro. É por isso que ela é um referencial padrão para a força dos cortes.

Para verificar sua compreensão, abra instalações com variáveis binárias, permita a divisão da demanda e mantenha o problema NP-difícil.

A localização de instalações é um modelo de custo fixo cuja relaxação é fraca até que as restrições de atribuição sejam reforçadas.
