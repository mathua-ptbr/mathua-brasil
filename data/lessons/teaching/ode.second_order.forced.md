# Oscilações forçadas

Oscilações forçadas fazem parte do currículo de equações diferenciais. Esta aula desenvolve a ideia em três seções, desde a imagem que define o conceito, passando pelo cálculo principal, até a interpretação.

## Osciladores forçados

Um oscilador forçado acrescenta um termo de excitação externa à equação massa-mola. A parte homogênea descreve o movimento natural do sistema, enquanto o termo de excitação descreve o que é feito a ele do exterior. Para uma força senoidal, a equação tem a forma m y linha linha mais c y linha mais k y igual a F0 cosseno de (ômega t). As constantes m, c e k são massa, amortecimento e rigidez, e F0 e ômega descrevem a força.

A solução geral é uma parte natural mais uma parte particular. Com amortecimento positivo, a parte natural decai, de modo que o comportamento a longo prazo é governado pela solução particular. Essa resposta em regime permanente tem a mesma frequência da força de excitação, mas geralmente amplitude e fase diferentes. Os rótulos transitório e regime permanente referem-se ao comportamento no tempo, não a equações diferentes.

A frequência natural é raiz de (k/m) quando não há amortecimento. Ela depende apenas do sistema, enquanto a frequência de excitação é escolhida pela força externa. A relação entre essas duas frequências determina se a resposta é pequena, grande ou ressonante.

## Ressonância

A ressonância ocorre quando a frequência de excitação se aproxima de uma frequência natural do sistema não amortecido. No caso não amortecido, a solução particular então contém um fator t, de modo que sua amplitude cresce sem limite. É por isso que uma raiz repetida na equação característica muda a forma da solução tentativa: a suposição usual de cosseno já é solução da equação homogênea e não pode funcionar novamente.

Com amortecimento, a resposta permanece finita, mas ainda pode ser muito grande perto da frequência de ressonância. O coeficiente de amortecimento limita a amplitude de pico e a desloca ligeiramente para baixo da frequência natural não amortecida. Um sistema levemente amortecido tem um pico agudo, enquanto o amortecimento intenso produz uma resposta larga e baixa.

A ressonância não é apenas uma curiosidade matemática. Ela explica por que os soldados quebram o passo sobre uma ponte, por que uma máquina de lavar treme em uma velocidade de rotação específica e por que circuitos sintonizados respondem fortemente a uma frequência. Os engenheiros ou evitam a faixa de ressonância ou adicionam amortecimento para que a resposta permaneça dentro de limites seguros.

## A solução particular

Para uma força senoidal e sem amortecimento, a solução particular tentativa é A cosseno de (ômega t) mais B seno de (ômega t). Substituindo na equação e igualando os coeficientes, obtêm-se A e B. Na ressonância, a tentativa deve ser multiplicada por t, produzindo termos como t seno de (ômega t). O fator t é a assinatura de uma frequência de excitação repetida.

Com amortecimento, a mesma forma tentativa funciona, mas a álgebra é mais longa porque a primeira derivada contribui com termos em seno e cosseno. A amplitude pode ser escrita como F0 dividido pela raiz quadrada de (k menos m ômega ao quadrado) ao quadrado mais (c ômega) ao quadrado. Esse denominador mede quão longe a frequência de excitação está da ressonância e quanto amortecimento está presente.

Depois de encontrar a solução particular, some a solução homogênea e aplique as condições iniciais à expressão combinada. Um erro comum é aplicar as condições iniciais apenas à solução particular. As constantes na parte homogênea são o que faz a solução completa satisfazer o deslocamento e a velocidade iniciais.
