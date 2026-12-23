# O Processo de Poisson

**Processo de Poisson:** as chegadas ocorrem de modo que o número em um intervalo de comprimento $t$ é Poisson com média $\lambda t$, e as contagens em intervalos disjuntos são independentes.

## Chegadas como uma contagem de Poisson

A contagem de chegadas em um intervalo de comprimento $t$ tem distribuição de Poisson cuja média é a taxa vezes o comprimento. Sua probabilidade de exatamente $k$ chegadas é $e^{-m} m^k / k!$ com $m = \lambda t$. O único parâmetro $m$ carrega tanto a taxa quanto o comprimento da janela, e é por isso que apenas o produto importa.

## Resolvido: uma taxa ao longo de um intervalo

Se o número médio de chegadas no intervalo é dois, a chance de exatamente uma chegada é $e^{-2} \cdot 2 = 0,270671$ com seis casas decimais. A chance de nenhuma chegada é $e^{-2} = 0,135335$. Calcular toda a distribuição a partir da única média é a parte rotineira de um modelo de Poisson.

## Os tempos de espera são exponenciais

O tempo de uma chegada até a próxima é exponencial com taxa $\lambda$, e os tempos entre chegadas são independentes. A exponencial não tem memória, então a espera esperada não depende de quanto tempo o intervalo atual já durou. Este é o análogo contínuo do tempo de espera geométrico em uma sequência de tentativas, e liga o processo à propriedade sem memória.
