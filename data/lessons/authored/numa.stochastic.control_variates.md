# Estimadores com variáveis de controle

Uma variável de controle é uma grandeza correlacionada cuja média é conhecida. Subtrair seu valor centrado do estimador remove parte do ruído.

## O estimador

\(\hat\theta=X-\beta(Y-\mu_Y)\), em que \(\mu_Y\) é conhecido. A correção tem média zero, então o estimador permanece não viesado para qualquer beta.

## Coeficiente ótimo

A variância é minimizada em \(\beta^{*}=\mathrm{Cov}(X,Y)/\mathrm{Var}(Y)\). A variância restante é \(\sigma_X^{2}(1-\rho^{2})\).

## Muitos controles

Várias variáveis de controle podem ser combinadas por um pequeno ajuste de mínimos quadrados. O ajuste custa pouco em comparação com a amostragem.

Para verificar seu entendimento, subtraia o controle centrado, use a razão de covariâncias e ajuste vários coeficientes.

Uma variável de controle gasta uma média conhecida para comprar uma variância menor.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
