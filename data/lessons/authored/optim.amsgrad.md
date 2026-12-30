# AMSGrad e memória de longo prazo

O segundo momento do Adam é uma média decrescente, então um único gradiente pequeno pode encolher o denominador e produzir um passo grande. O AMSGrad mantém o máximo do segundo momento em vez disso.

## O máximo

O denominador usa o maior segundo momento decrescido visto até agora. Ele, portanto, nunca diminui, o que impede que o passo cresça após um período de calmaria.

## A consequência

Os passos tornam-se não crescentes para uma magnitude de gradiente fixa. Análises de convergência que falham para o Adam em alguns cenários valem para a forma com máximo, ao custo de uma resposta mais lenta a regiões genuinamente mais fáceis.

## Quando isso importa

A diferença é maior em cenários adversariais ou esparsos, nos quais a escala do gradiente muda bruscamente. Em problemas suaves e bem escalonados, os dois métodos se comportam de forma quase idêntica.

Para verificar seu entendimento, mantenha o maior segundo momento, torne os passos não crescentes e espere cenários esparsos.

O AMSGrad é um lembrete de que uma média decrescente pode ocultar a maior escala que uma coordenada já viu, e que a escolha da forma da memória faz parte do método.
