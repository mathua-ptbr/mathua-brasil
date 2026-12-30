# Minimização ciente da nitidez

A minimização ciente da nitidez busca um ponto cuja perda permaneça baixa em uma pequena vizinhança, e não apenas no próprio ponto. O objetivo é um máximo sobre uma perturbação, então o método é um problema minimax com um passo interno de subida.

## O passo interno de subida

O método calcula o gradiente, move-se para o ponto que maximiza a perda dentro de uma bola e calcula o gradiente nesse ponto. O tamanho da perturbação é o raio da bola e geralmente é pequeno.

## O passo externo

A atualização usa o gradiente no ponto perturbado com um tamanho de passo normal. O ponto perturbado é descartado, então o método paga um gradiente extra por passo.

## Por que a nitidez importa

Um mínimo plano tolera um deslocamento entre as distribuições de treino e de implantação. Resultados empíricos mostram melhor generalização, embora parte do efeito possa vir da regularização implícita do passo perturbado.

Para verificar seu entendimento, calcule o gradiente, use o gradiente perturbado e prefira um mínimo plano.

A minimização ciente da nitidez é um método minimax cujo adversário é uma pequena bola em torno dos parâmetros.
