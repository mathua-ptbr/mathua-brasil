# O problema dual de programação linear

Todo problema de programação linear tem um dual, construído a partir dos mesmos dados com os papéis do objetivo e do lado direito trocados. O dual tem uma variável para cada restrição do primal e uma restrição para cada variável do primal. A dualidade fraca diz que todo valor viável do dual limita todo valor viável do primal, o que é a fonte dos certificados de otimalidade.

## Escrevendo o dual

Para um primal com objetivo de minimização, restrições de igualdade e variáveis não negativas, o dual maximiza o produto do lado direito pelas variáveis duais, sujeito a que a transposta da matriz de restrições multiplicada por essas variáveis seja no máximo os custos do objetivo. A direção de cada restrição dual decorre da restrição de sinal da variável primal correspondente.

## Lendo uma variável dual

Uma variável dual está associada a uma restrição do primal e mede a sensibilidade do valor ótimo ao lado direito dessa restrição. Seu sinal e seu tamanho só têm significado na otimalidade ou dentro de um intervalo. Lê-la corretamente exige conhecer a forma do primal e as convenções de sinal.

## Comparando dimensões

O primal tem tantas restrições quantas variáveis tem o dual, e tantas variáveis quantas restrições tem o dual. A matriz de restrições do dual é a transposta da matriz do primal. Conferir essas contagens após uma conversão detecta o erro de transcrição mais comum.

O dual não é um segundo problema a ser resolvido do zero. É um certificado, um relatório de sensibilidade e um limitante, todos codificados na mesma matriz.
