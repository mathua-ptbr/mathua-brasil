# Sistemas de Newton regularizados

Um sistema de Newton com uma Hessiana singular ou indefinida não tem solução útil. Adicionar um múltiplo da identidade torna-a positiva definida e limita o passo, que é o princípio por trás de Levenberg-Marquardt.

## O amortecimento

O sistema deslocado resolve um passo que equilibra a direção de Newton contra uma direção de gradiente. À medida que o amortecimento cresce, o passo encolhe em direção ao gradiente negativo escalonado.

## A regra de atualização

Se o passo reduz o modelo conforme previsto, o amortecimento é reduzido. Se não, o amortecimento é aumentado e o passo é recalculado, o que é uma atualização de região de confiança expressa como penalidade.

## A leitura de Levenberg-Marquardt

Para um objetivo de mínimos quadrados, o sistema amortecido interpola entre Gauss-Newton e a descida do gradiente. A interpolação é suave e monótona no parâmetro de amortecimento.

Para verificar seu entendimento, desloque a Hessiana, compare o previsto e o real e comece por Gauss-Newton.

A regularização é como um método de Newton sobrevive a uma Hessiana ruim, e a atualização do amortecimento é a mesma troca que uma região de confiança faz explicitamente.
