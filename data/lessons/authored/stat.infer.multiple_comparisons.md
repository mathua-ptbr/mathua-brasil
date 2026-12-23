# Múltiplas comparações e taxa de falsas descobertas

O teste múltiplo aumenta a chance de um falso positivo quando muitas hipóteses são testadas ao mesmo tempo. Bonferroni controla a taxa de erro por família, e Benjamini-Hochberg controla a taxa de falsas descobertas.

## Correção de Bonferroni

Bonferroni divide a taxa de erro alvo pelo número de testes. Um valor-p é rejeitado quando é no máximo alfa dividido por m. A regra é simples e controla a taxa de erro por família sem suposições sobre dependência.

## Erro por família

A taxa de erro por família é a probabilidade de pelo menos uma rejeição falsa. O limite de Bonferroni é alfa vezes m antes da correção. É conservador quando muitos testes são correlacionados.

## Benjamini-Hochberg

Ordene os valores-p do menor para o maior. Compare o i-ésimo valor-p com i vezes alfa dividido por m e tome o maior i que passa. Essa regra de passo crescente controla a taxa de falsas descobertas sob independência ou dependência positiva.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção para que os três movimentos permaneçam conectados.
