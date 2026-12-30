# Sobreajuste e Generalização

**Sobreajuste:** erro de treino muito abaixo do erro de teste, o modelo memorizou ruído em vez de padrão. Ajuste adequado significa ambos baixos e próximos; subajuste significa ambos altos. Apenas o erro de teste mede a generalização.

## Resolvido: três ajustes polinomiais

Tome 20 pontos com ruído de uma cúbica e ajuste polinômios de grau 2, 4 e 12:
1. Grau 2 subajusta: erro de treino cerca de 1,8, erro de teste cerca de 1,9, ambos altos, a curva é rígida demais.
2. Grau 12 sobreajusta: erro de treino próximo de 0,05, erro de teste cerca de 3,4, ele atravessa cada ponto com ruído e oscila violentamente entre eles.
3. Grau 4 equilibra: erro de treino cerca de 0,9, erro de teste cerca de 1,0, ambos baixos e próximos.

Assim, a capacidade tem um ponto ideal: o erro de teste cai enquanto o modelo aprende o sinal, depois sobe quando ele começa a ajustar o ruído.

## Resolvido: lendo a curva de capacidade

Tome o erro de teste plotado em função da capacidade do modelo:
1. À esquerda (modelos minúsculos) ambos os erros são altos, subajuste, adicione capacidade.
2. No meio, o erro de teste atinge o mínimo enquanto o erro de treino continua caindo; a lacuna que se abre além do mínimo é sobreajuste.
3. O mínimo marca a melhor capacidade; tudo à direita dele troca ajuste de treino por acurácia de teste.

Assim, a forma de U do erro de teste em função da capacidade diagnostica o regime: caindo significa subajuste, subindo significa sobreajuste.

## Quando mais dados resolvem

O sobreajuste é um descompasso entre dados e capacidade, então mais amostras de treino reduzem a lacuna: o polinômio de grau 12 acima generaliza quando recebe 200 pontos em vez de 20. Quando os dados não podem crescer, reduza o modelo ou regularize.
