import csv
import matplotlib.pyplot as plt

km = []
price = []

with open("data.csv", newline="") as f:
	reader = csv.DictReader(f)
	for row in reader:
		km.append(float(row["km"]))
		price.append(float(row["price"]))

line_km = []
line_price = []

with open("line.csv", newline="") as f:
	reader = csv.DictReader(f)
	for row in reader:
		line_km.append(float(row["km"]))
		line_price.append(float(row["price"]))

plt.scatter(km, price, color="blue", label="Data points")
plt.plot(line_km, line_price, color="red", label="Regression line")

plt.xlabel("Mileage (km)")
plt.ylabel("Price")
plt.title("Linear Regression - Car Price Estimation")
plt.legend()
plt.grid(True)

plt.show()
