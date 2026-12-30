# Conjuntos de realimentação de arcos mínimos

## Ciclos direcionados

Um ciclo direcionado é um passeio direcionado fechado que retorna ao seu início sem repetir um arco. Remover um conjunto de realimentação de arcos quebra todos os ciclos direcionados. O tamanho mínimo é o número de realimentação de arcos.

Um grafo sem ciclos direcionados é um grafo direcionado acíclico. O conjunto de realimentação de arcos é o menor conjunto de arcos cuja remoção deixa um DAG.

## Removendo arcos

Verifique um conjunto proposto excluindo seus arcos e procurando por um ciclo direcionado remanescente. Um único ciclo remanescente significa que o conjunto não é um conjunto de realimentação de arcos.

O tamanho mínimo nem sempre é um. Ciclos direcionados disjuntos precisam cada um de pelo menos um arco removido, então o mínimo é pelo menos o número de ciclos disjuntos.

## Resto acíclico

Após remover um arco de um ciclo direcionado, os arcos restantes formam um caminho direcionado. Um caminho não tem ciclo direcionado. Vários ciclos exigem uma remoção cada.

Conte os arcos restantes para verificar a aritmética. Se o grafo original tem m arcos e k ciclos disjuntos, remover um arco por ciclo deixa m - k arcos.

Uma verificação final é reafirmar a resposta nas unidades e no contexto da questão original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
