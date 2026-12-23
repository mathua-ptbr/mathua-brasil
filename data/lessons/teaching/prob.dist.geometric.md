# A distribuição geométrica

A distribuição geométrica faz parte do currículo de teoria das probabilidades. Esta aula desenvolve a ideia em três seções, desde a imagem que a define, passando pelo cálculo principal, até a interpretação.

## O modelo geométrico

Uma variável aleatória geométrica conta o número de ensaios de Bernoulli independentes necessários para obter o primeiro sucesso. Se cada ensaio tem probabilidade de sucesso p, então o primeiro sucesso ocorre no ensaio k exatamente quando os primeiros k-1 ensaios falham e o ensaio k tem sucesso. Isso dá a função de probabilidade P(X = k) = (1-p)^(k-1) p para k = 1, 2, 3, e assim por diante. O parâmetro p deve estar estritamente entre zero e um, porque p = 0 nunca produz um sucesso e p = 1 tem sucesso já no primeiro ensaio.

A distribuição é um modelo para tempos de espera em um experimento repetido. Ela descreve o número de lançamentos de uma moeda até a primeira cara, o número de itens inspecionados até o primeiro defeituoso, ou o número de tentativas antes de uma conexão ser bem-sucedida. Cada ensaio deve ser independente dos demais e deve ter a mesma probabilidade de sucesso. Quando essas hipóteses falham, o modelo geométrico não é apropriado, mesmo que os resultados pareçam semelhantes.

Um cálculo curto soma a série geométrica e confirma que as probabilidades somam um. A probabilidade da cauda é especialmente simples: P(X > k) = (1-p)^k, porque os primeiros k ensaios devem todos falhar. Essa fórmula é útil sempre que uma questão pede pelo menos ou mais do que um número declarado de ensaios, e evita somar uma longa série finita.

## Média e variância

O valor esperado de uma variável aleatória geométrica é 1/p. Isso corresponde à intuição: se um ensaio tem sucesso uma vez em quatro, a espera média é de quatro ensaios. A variância é (1-p)/p^2, então a dispersão cresce rapidamente à medida que p se torna pequeno. Um sucesso raro produz um tempo de espera longo e altamente variável, enquanto um sucesso comum produz um tempo curto e previsível.

Esses momentos podem ser obtidos derivando a série geométrica, mas a propriedade sem memória oferece um caminho mais rápido. Após qualquer número de falhas, o tempo de espera restante tem a mesma distribuição que o tempo de espera original. O passado não altera as chances de sucesso futuro, então a espera adicional esperada continua sendo 1/p. Este é o análogo discreto da distribuição exponencial.

Quando um problema fornece a média em vez da probabilidade de sucesso, inverta a fórmula para obter p = 1 / média. Esse passo é comum em questões aplicadas. Sempre verifique que a probabilidade resultante está entre zero e um antes de usá-la, porque uma média menor que um é impossível para uma contagem geométrica.

## A propriedade sem memória

A característica que define a distribuição geométrica é a ausência de memória: P(X > m + n | X > m) = P(X > n). Dado que os primeiros m ensaios falharam, a chance de esperar pelo menos n ensaios a mais é a mesma que a chance de esperar pelo menos n ensaios desde o início. A condição apenas remove uma sequência conhecida de falhas, e ensaios independentes tornam essa informação irrelevante para o futuro.

Essa propriedade distingue o modelo geométrico da maioria das outras distribuições de contagem. Uma soma de variáveis geométricas não é geométrica, e uma distribuição com probabilidade de sucesso variável também não é geométrica. A propriedade também fornece um teste rápido: se um modelo proposto de tempo de espera não satisfaz a identidade condicional, ele não pode ser geométrico.

A contraparte contínua é a distribuição exponencial, que é a única distribuição contínua sem memória. Ambos os modelos aparecem em problemas de confiabilidade e de filas. Reconhecer a estrutura compartilhada ajuda ao traduzir uma contagem discreta em um tempo contínuo, e explica por que as mesmas fórmulas exponenciais continuam aparecendo nos dois contextos.
