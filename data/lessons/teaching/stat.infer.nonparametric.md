# Testes não paramétricos

**Teste não paramétrico:** Um teste que não assume uma distribuição específica para a população, trabalhando frequentemente com sinais ou postos em vez dos valores brutos. O teste dos sinais e o teste de postos sinalizados de Wilcoxon são os exemplos pareados padrão.

## Quando a normalidade não está disponível

Amostras pequenas, dados ordinais e valores atípicos extremos comprometem os testes que assumem normalidade. Um teste não paramétrico substitui a suposição de distribuição por uma mais fraca, geralmente apenas que as observações são independentes e provêm de uma distribuição contínua sob a hipótese nula.

## Resolvido: o teste dos sinais

1. Para dados pareados, registre apenas se cada diferença é positiva ou negativa.
2. Sob a hipótese nula de nenhum efeito, cada sinal é igualmente provável, então o número de sinais positivos é binomial com $n$ tentativas e $p = 1/2$.
3. Compare a contagem observada com essa distribuição binomial; uma contagem extrema é evidência contra a hipótese nula.

## Postos e o custo de menos suposições

O teste de postos sinalizados de Wilcoxon ordena as diferenças absolutas antes de comparar as somas positivas e negativas, o que recupera alguma informação sobre a magnitude. Suponha que oito pares forneçam as diferenças

$$2,\ -1,\ 5,\ 8,\ -3,\ 4,\ 6,\ -2.$$

Seus valores absolutos são 2, 1, 5, 8, 3, 4, 6 e 2. Ordenando do menor para o maior, obtêm-se os postos 2, 1, 5, 8, 3, 4, 7 e 6 na ordem original; as duas diferenças de tamanho 2 compartilham os postos empatados 2 e 3, então cada uma recebe 2,5. As diferenças positivas contribuem então com

$$2{,}5 + 6 + 8 + 5 + 7 = 28{,}5,$$

e as diferenças negativas contribuem com

$$1 + 4 + 2{,}5 = 7{,}5.$$

O teste compara essas duas somas. Um desequilíbrio grande é evidência de que a mediana das diferenças não é zero, enquanto um desequilíbrio pequeno é consistente com nenhum efeito.

Descartar as magnitudes custa poder quando as suposições paramétricas de fato se verificam. O teste de postos sinalizados também assume que as diferenças são simétricas em relação à sua mediana, e os empates precisam de uma correção. Escolha a via não paramétrica quando as suposições forem duvidosas, não apenas porque ela soa mais segura. Com dados pareados claramente normais e sem valores atípicos graves, o teste $t$ pareado costuma ser a melhor escolha.
