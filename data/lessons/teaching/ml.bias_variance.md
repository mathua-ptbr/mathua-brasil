# O dilema viés-variância

## Decompondo o erro

O erro quadrático médio esperado de predição de um modelo aprendido se divide em três partes: o viés quadrático da família de modelos, a variância do modelo ajustado em torno de sua própria média e o ruído irredutível no alvo.

O viés mede o quão distante a predição média está da verdade. A variância mede o quanto a predição se move quando a amostra de treino muda.

## Complexidade do modelo

Modelos simples tendem a ter viés alto e variância baixa, enquanto modelos flexíveis tendem a ter viés baixo e variância alta. Ao percorrer esse espectro, troca-se um componente pelo outro.

O melhor erro esperado ocorre onde a soma do viés quadrático com a variância é menor, o que não é necessariamente no modelo mais flexível.

## A média reduz a variância

Se n predições independentes têm cada uma variância v, a média delas tem variância v dividida por n. Os ensembles exploram esse efeito combinando muitos modelos cujos erros não são perfeitamente correlacionados.

A regularização também reduz a variância ao restringir os parâmetros ajustados, ao custo de introduzir uma pequena quantidade de viés.
