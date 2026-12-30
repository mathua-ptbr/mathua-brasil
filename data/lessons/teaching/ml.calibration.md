# Calibração e Diagramas de Confiabilidade

**Calibrado:** A confiança prevista corresponde à acurácia empírica: entre as previsões feitas com confiança $p$, cerca de uma fração $p$ está correta. Um diagrama de confiabilidade agrupa as previsões por confiança e plota a acurácia contra ela; a calibração perfeita é a diagonal.

## Resolvido: um cálculo de ECE

Considere 200 previsões divididas em dois intervalos de 100, com lacunas $|acc - conf|$ de 0,2 e 0,0:
1. Pondere cada intervalo pela sua proporção: $100/200 = 0,5$ cada.
2. Contribuições dos intervalos: $0,5\cdot 0,2 = 0,10$ e $0,5\cdot 0,0 = 0$.
3. Erro de Calibração Esperado $\text{ECE} = 0,10 + 0 = 0,10$.

Assim, o ECE é uma média ponderada das lacunas em relação à diagonal: intervalos grandes de confiantes-errados o dominam.

## Resolvido: excesso de confiança de vinte pontos

Considere 100 previsões com 80 por cento de confiança e apenas 60 corretas:
1. Acurácia 0,6 contra confiança 0,8: a lacuna é 0,2, excesso de confiança de vinte pontos.
2. Se este intervalo contém todos os dados, $\text{ECE} = 0,2$.
3. O escalonamento por temperatura divide os logits $z/T$ e ajusta $T$ na validação para fechar a lacuna, tornando mais nítido ($T < 1$) ou mais suave ($T > 1$) sem alterar as classes previstas.

Assim, a descalibração é corrigível a posteriori: reescale a confiança, mantenha as decisões, meça novamente o ECE.

## Quando a calibração engana

Um modelo que prevê a taxa base em todos os lugares é perfeitamente calibrado e perfeitamente inútil; a calibração ignora a nitidez (resolução entre as classes). Relate o ECE ao lado da acurácia e da AUC: a calibração diz se devemos confiar nos números, não se o modelo discrimina.
