# Parada antecipada

## Monitoramento da validação

A parada antecipada monitora uma métrica de validação durante o treinamento e encerra a execução quando a métrica não melhora por um número fixo de épocas. Esse número é a paciência.

Se a melhor época de validação é b e a paciência é p, o treinamento para na época b mais p. O modelo final costuma ser o checkpoint da época b, e não o da última época.

## Por que funciona

O erro de treinamento geralmente continua caindo enquanto o erro de validação acaba subindo, o que é a assinatura do sobreajuste (overfitting). Parar próximo do mínimo da curva de validação mantém o modelo antes dessa inversão.

A parada antecipada atua como uma forma de regularização, pois limita o quanto os parâmetros podem se afastar de seus valores iniciais. É barata porque não exige nenhuma mudança no objetivo de treinamento.

## Contabilidade

Se o treinamento pode rodar até um orçamento fixo de T épocas, parar na época b mais p economiza T menos b menos p épocas em comparação com usar o orçamento inteiro.

O melhor checkpoint é restaurado após a parada. Retomar a partir desse ponto com uma taxa de aprendizado menor é uma alternativa comum a uma única decisão de parada.
