# Log loss e regras de pontuação próprias

O log loss pontua uma probabilidade prevista para um rótulo binário. É uma regra de pontuação própria, então probabilidades honestas são recompensadas em vez de palpites confiantes.

## Log loss para um exemplo

Para um rótulo positivo e probabilidade prevista p, o log loss é menos o logaritmo de p. Na base 2, a resposta é um número exato de bits. Uma probabilidade prevista menor para o rótulo verdadeiro gera uma perda maior.

## Regras de pontuação próprias

Uma regra de pontuação é própria quando a pontuação esperada é otimizada pela probabilidade verdadeira. O log loss tem essa propriedade. A acurácia sozinha não recompensa probabilidades calibradas.

## Log loss e acurácia

A acurácia conta rótulos corretos e ignora a confiança. O log loss penaliza fortemente erros confiantes. Dois modelos com acurácia igual podem ter log loss muito diferentes.

A prática conecta as três seções: enunciar a relação, realizar o cálculo e interpretar o resultado. Um segundo método é uma verificação útil quando houver um disponível.

Uma resposta completa enuncia a relação que governa o problema, substitui os valores dados e reporta o resultado com o sinal e as unidades corretos.
