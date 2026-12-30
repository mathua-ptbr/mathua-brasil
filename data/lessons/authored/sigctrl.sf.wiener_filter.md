# Filtragem ótima de Wiener para sinais ruidosos

O filtro de Wiener é o estimador linear que minimiza o erro quadrático médio quando o sinal e o ruído aditivo são conjuntamente estacionários com densidades espectrais de potência conhecidas. Na solução não causal no domínio da frequência, o ganho ótimo em cada frequência é uma razão entre a densidade espectral de potência do sinal e a densidade espectral de potência total (sinal mais ruído). O erro residual e o erro quadrático médio normalizado quantificam quanto ruído permanece após a filtragem.

## Definição

Seja o sinal observado $z(t)=s(t)+n(t)$, em que $s$ e $n$ são processos estacionários no sentido amplo, de média zero e não correlacionados, com densidades espectrais de potência $S_{ss}(\omega)$ e $S_{nn}(\omega)$. O filtro de Wiener ótimo não causal tem resposta em frequência $H(\omega)=\frac{S_{ss}(\omega)}{S_{ss}(\omega)+S_{nn}(\omega)}$. A densidade espectral do erro quadrático médio mínimo é $S_{ee}(\omega)=\frac{S_{ss}(\omega)S_{nn}(\omega)}{S_{ss}(\omega)+S_{nn}(\omega)}$, e o erro quadrático médio normalizado em uma frequência é $S_{ee}/S_{ss}=S_{nn}/(S_{ss}+S_{nn})$. A filtragem de Wiener causal exige fatoração espectral e, em geral, fornece um erro diferente e maior.

## Ganho ótimo no domínio da frequência

Em uma única frequência, o ganho de Wiener $H=S_{ss}/(S_{ss}+S_{nn})$ está estritamente entre zero e um para densidades espectrais positivas. Ele é igual à razão sinal-ruído dividida por um mais essa razão. Quando a potência do sinal é muito maior que a potência do ruído, o ganho tende a um, deixando a observação praticamente inalterada; quando o ruído domina, o ganho tende a zero, suprimindo tanto o sinal quanto o ruído naquela frequência.

## Espectro do erro residual

O erro após o filtro ótimo tem densidade espectral $S_{ee}=S_{ss}S_{nn}/(S_{ss}+S_{nn})$. Esse valor é menor que $S_{ss}$ e que $S_{nn}$ individualmente, porque o filtro equilibra a atenuação do ruído com a distorção do sinal. Se a densidade do ruído tende a zero, o erro residual tende a zero; se a densidade do sinal tende a zero, o erro residual também se anula, pois a supressão completa não gera erro quando não há sinal a distorcer.

## Erro quadrático médio normalizado

Dividindo o erro residual pela densidade espectral de potência do sinal, obtém-se o erro normalizado $S_{nn}/(S_{ss}+S_{nn})$, uma fração adimensional em $(0,1)$. Ele é igual ao inverso de um mais a razão sinal-ruído naquela frequência. No limite de razão sinal-ruído alta, o erro normalizado tende a zero; quando as potências de sinal e ruído são iguais, o erro normalizado é exatamente um meio, independentemente da escala comum.

## Dedução

Para uma componente de frequência, escreva a estimativa como $\hat S=H Z$ e minimize $J(H)=\mathbb{E}|\hat S-S|^2$. Expandindo com sinal e ruído não correlacionados, obtém-se $J=|H|^2(S_{ss}+S_{nn})-2\operatorname{Re}(H)S_{ss}+S_{ss}$. Completando o quadrado no plano complexo, obtém-se o mínimo em $H=S_{ss}/(S_{ss}+S_{nn})$ real e não negativo, com valor mínimo $S_{ss}S_{nn}/(S_{ss}+S_{nn})$. Dividindo por $S_{ss}$, obtém-se a fração normalizada. A restrição de causalidade impede o uso de observações futuras e exige projeção com um fator espectral causal.

## Exemplo resolvido

Suponha que, em uma frequência, $S_{ss}=60$ e $S_{nn}=20$ em unidades compatíveis. O ganho ótimo é $H=60/(60+20)=0,75$. A densidade espectral do erro residual é $S_{ee}=60\times20/80=15,00$, e o erro quadrático médio normalizado é $20/(60+20)=0,25$. Assim, um quarto da potência do sinal permanece como erro de estimação inevitável naquela frequência.

## Contraexemplo

Usar $H=S_{ss}/S_{nn}$ ou $H=1/(1+S_{nn}/S_{ss})$ não é equivalente à razão de Wiener. Com densidades iguais $S_{ss}=S_{nn}=1$, o ganho correto é $1/2$, com erro residual $1/2$. Escolher $H=S_{ss}/S_{nn}=1$ deixa o ruído inalterado e fornece erro 1, enquanto escolher $H=1/(1+1)=1/2$ coincide aqui por acaso, mas falha em outras razões, pois é o complemento da expressão correta. Testar densidades desiguais expõe o erro.

### Erro comum

Erros comuns incluem confundir o ganho de Wiener com a função de sensibilidade, abandonar a hipótese de que sinal e ruído são não correlacionados e usar a fórmula não causal como se fosse causal. Outro erro é relatar o erro residual como redução de ruído sem verificar se a distorção do sinal aumentou; o filtro de Wiener minimiza o erro quadrático médio total, e não apenas a potência do ruído.

## Conceitos relacionados

Esta aula se baseia em Autocorrelação e densidade espectral de potência de Wiener-Khinchin. Ela prepara a filtragem de Kalman-Bucy, a robustez LQG e H-infinito e o teste de posto de controlabilidade de Kalman e a gramiana.
