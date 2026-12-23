# Funções Características de Somas

**Somas:** a função característica de uma soma de variáveis independentes é o produto de suas funções características, de modo que a convolução das distribuições se torna a multiplicação das transformadas.

## A regra do produto

Para variáveis independentes, a esperança da exponencial da soma se fatora no produto das duas esperanças, porque a exponencial de uma soma é o produto das exponenciais e a independência fatora as esperanças. A transformada da soma é, portanto, o produto das duas transformadas. Esta é a propriedade mais útil da transformada.

## A convolução se torna multiplicação

A distribuição de uma soma de variáveis independentes é a convolução de suas distribuições. Sob a transformada, a convolução se torna um produto comum, de modo que integrais de convolução difíceis são substituídas por álgebra. É por isso que a transformada é a ferramenta padrão para somas, e por isso ela é uma transformada de Fourier disfarçada.

## Sem independência

Quando as variáveis são dependentes, a regra do produto falha e a transformada conjunta é necessária, calculada ao longo da diagonal onde os dois parâmetros coincidem. A fatoração da transformada conjunta é, de fato, equivalente à independência, o que é uma afirmação mais forte do que o anulamento da covariância. A independência é exatamente a hipótese que torna a regra do produto disponível.
