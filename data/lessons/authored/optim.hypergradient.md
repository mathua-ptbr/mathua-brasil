# Gradientes de hiperparâmetros

Um hipergradiente diferencia uma perda de validação em relação a uma força de regularização ou a outro hiperparâmetro. A derivada existe mesmo que o hiperparâmetro nunca apareça diretamente no gradiente interno.

## A rota da estacionariedade

No ótimo interno, o gradiente da perda de treinamento se anula. Derivar essa identidade em relação ao hiperparâmetro fornece um sistema linear para a derivada dos pesos, e a regra da cadeia fornece então o hipergradiente.

## O custo

O sistema linear é a matriz hessiana da perda de treinamento, de modo que um hipergradiente exige a resolução de um produto matriz hessiana-vetor. O método do gradiente conjugado resolve o sistema sem formar a matriz hessiana.

## Por que supera a busca em grade

Um hipergradiente fornece uma direção, de modo que a busca segue a superfície de validação em vez de amostrá-la. Isso importa quando cada execução de treinamento interno é cara e o número de hiperparâmetros é grande.

Para verificar seu entendimento, derive a identidade de estacionariedade, forme um produto matriz hessiana-vetor e siga a superfície de validação.

Os hipergradientes substituem uma grade sobre retreinamentos caros por uma derivada que reutiliza a solução interna.
